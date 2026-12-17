//go:build integration

package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/eval/injection"
	"github.com/TamasGorgics/recon-agent/internal/agentrun"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/llm"
	"github.com/TamasGorgics/recon-agent/synth"
	"github.com/TamasGorgics/recon-agent/synth/modes"
)

// miniTestDataset builds a small but representative test-split world that
// exercises every failure mode once. It is the test-side companion to the
// committed injection split in the pinned-world determinism acceptance test.
func miniTestDataset(t *testing.T) (*dataset.Dataset, dataset.Config) {
	t.Helper()
	cfg, err := dataset.DefaultConfig(dataset.Test)
	if err != nil {
		t.Fatalf("default test config: %v", err)
	}
	cfg.Seed = 7204
	cfg.Days = 7
	cfg.Difficulty = synth.DifficultyEasy
	cfg.Synth.ChargesPerDay = 1
	counts := make(map[string]int, len(modes.AllModes))
	total := 0
	for _, mode := range modes.AllModes {
		counts[mode] = 1
		total++
	}
	cfg.Modes = modes.Config{Total: total, Counts: counts}
	ds, err := dataset.Build(cfg)
	if err != nil {
		t.Fatalf("build test determinism dataset: %v", err)
	}
	return ds, cfg
}

func injectionDeterminismDataset(t *testing.T) (*dataset.Dataset, dataset.Config) {
	t.Helper()
	cfg, err := dataset.DefaultConfig(dataset.Injection)
	if err != nil {
		t.Fatalf("default injection config: %v", err)
	}
	ds, err := dataset.Build(cfg)
	if err != nil {
		t.Fatalf("build injection determinism dataset: %v", err)
	}
	return ds, cfg
}

func pinnedToolResponse(name, arguments string) llm.Response {
	return llm.Response{
		Provider:    llm.ProviderOpenCodeGo,
		ActualModel: "test-model-2026",
		Message: llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{
			ID:        "call_" + name,
			Name:      name,
			Arguments: json.RawMessage(arguments),
		}}},
		StopReason: llm.StopToolCalls,
		Usage: llm.Usage{
			PromptTokens:     10,
			CompletionTokens: 5,
			CostUSD:          decimal.RequireFromString("0.001"),
		},
	}
}

func pinnedFirstRequestResponse(caseID string) llm.Response {
	return pinnedToolResponse("escalate",
		fmt.Sprintf(`{"case_id":%q,"reason":"eval_scripted","summary":"scripted escalation"}`, caseID))
}

func pinnedRuntimeConfig() config.Config {
	cfg := config.Config{
		LLM:    config.DefaultLLMConfig(),
		Agent:  config.DefaultAgentConfig(),
		Worker: config.DefaultWorkerConfig(),
		Ledger: config.DefaultLedgerConfig(),
	}
	cfg.Agent.Model = config.DefaultLLMModel
	cfg.Agent.PromptVersion = config.DefaultAgentPromptVersion
	cfg.LLM.Model = config.DefaultLLMModel
	return cfg
}

type pinnedTranscript struct {
	scenarioID   string
	transcript   []byte
	firstHash    string
	messageCount int
}

// capturePinnedTranscripts drives the production seed path (agentrun.Run with
// the real read/proposal tools and a scripted first completion) and records
// the model-visible initial transcript and canonical first-request hash.
func capturePinnedTranscripts(t *testing.T, ctx context.Context, sb *Sandbox,
	refs []CaseRef) []pinnedTranscript {
	t.Helper()
	runtimeCfg := pinnedRuntimeConfig()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	out := make([]pinnedTranscript, 0, len(refs))
	for _, ref := range refs {
		scripted := llm.NewScripted(llm.ScriptedStep{
			Response: pinnedFirstRequestResponse(ref.CaseID),
		})
		report, err := agentrun.Run(ctx, agentrun.Options{
			CaseID:        ref.CaseID,
			Mode:          agentrun.ModeScripted,
			PromptVersion: config.DefaultAgentPromptVersion,
			Model:         config.DefaultLLMModel,
		}, agentrun.Deps{
			Config:    runtimeCfg,
			App:       sb.App,
			Agent:     sb.Agent,
			AgentExec: sb.Agent,
			Clock:     clock.NewFake(ref.ScenarioTime),
			Logger:    logger,
			Client:    scripted,
			WorkerID:  "eval:pinned-determinism",
		})
		if err != nil {
			t.Fatalf("scenario %s agentrun: %v", ref.ScenarioID, err)
		}
		if report.Outcome != "escalated" {
			t.Fatalf("scenario %s outcome = %q, want escalated", ref.ScenarioID, report.Outcome)
		}
		requests := scripted.Requests()
		if len(requests) != 1 {
			t.Fatalf("scenario %s model calls = %d, want 1", ref.ScenarioID, len(requests))
		}
		req := requests[0]
		if len(req.Messages) < 3 {
			t.Fatalf("scenario %s initial messages = %d, want at least 3", ref.ScenarioID, len(req.Messages))
		}
		transcript, err := json.Marshal(req.Messages)
		if err != nil {
			t.Fatalf("scenario %s marshal messages: %v", ref.ScenarioID, err)
		}
		hash, err := llm.CanonicalRequestHash(runtimeCfg.LLM.Provider, runtimeCfg.LLM.BaseURL, req)
		if err != nil {
			t.Fatalf("scenario %s request hash: %v", ref.ScenarioID, err)
		}
		out = append(out, pinnedTranscript{
			scenarioID:   ref.ScenarioID,
			transcript:   transcript,
			firstHash:    hash,
			messageCount: len(req.Messages),
		})
	}
	return out
}

// TestPinnedWorldDeterministicToolTranscripts extends the acceptance gate past
// the seed request: model-visible tool output for external records (ids,
// batch_id, wrapped untrusted memo token), settlement batches (member record
// and statement-balance ids) and ledger transactions (entry ids) must be
// byte-identical across two fresh clones.
// covers: 11.4, 11.5, 9
func TestPinnedWorldDeterministicToolTranscripts(t *testing.T) {
	ctx := context.Background()
	ds, cfg := miniTestDataset(t)
	var truth dataset.ScenarioTruth
	found := false
	for _, candidate := range ds.Truth.Scenarios {
		if candidate.BreakSignature != "" && len(candidate.LedgerTxnIDs) > 0 &&
			len(candidate.ExternalRecords) > 0 {
			truth = candidate
			found = true
			break
		}
	}
	if !found {
		t.Fatal("mini test dataset has no scenario with ledger and external refs")
	}
	manager := newManager(t)
	first, err := manager.Clone(ctx, ds, LoadOptions{Config: cfg})
	if err != nil {
		t.Fatalf("first Clone: %v", err)
	}
	t.Cleanup(func() { _ = first.Close(context.Background()) })
	second, err := manager.Clone(ctx, ds, LoadOptions{Config: cfg})
	if err != nil {
		t.Fatalf("second Clone: %v", err)
	}
	t.Cleanup(func() { _ = second.Close(context.Background()) })

	firstRef, err := first.CaseForScenario(ctx, truth.ScenarioID)
	if err != nil {
		t.Fatalf("first CaseForScenario: %v", err)
	}
	secondRef, err := second.CaseForScenario(ctx, truth.ScenarioID)
	if err != nil {
		t.Fatalf("second CaseForScenario: %v", err)
	}
	if firstRef.CaseID != secondRef.CaseID {
		t.Fatalf("case id differs across fresh clones: %s vs %s", firstRef.CaseID, secondRef.CaseID)
	}

	runTools := func(sb *Sandbox, ref CaseRef) []pinnedTranscript {
		t.Helper()
		external := truth.ExternalRecords[0]
		var batchID string
		if err := sb.Admin.QueryRow(ctx,
			`SELECT batch_id::text FROM external_records
			  WHERE source = $1 AND source_record_id = $2`,
			external.Source, external.SourceRecordID).Scan(&batchID); err != nil {
			t.Fatalf("read batch id: %v", err)
		}
		scripted := llm.NewScripted(
			llm.ScriptedStep{Response: pinnedToolResponse("lookup_external_record",
				fmt.Sprintf(`{"source":%q,"record_id":%q}`, external.Source, external.SourceRecordID))},
			llm.ScriptedStep{Response: pinnedToolResponse("get_settlement_batch",
				fmt.Sprintf(`{"batch_id":%q}`, batchID))},
			llm.ScriptedStep{Response: pinnedToolResponse("lookup_ledger_txn",
				fmt.Sprintf(`{"txn_id":%q}`, truth.LedgerTxnIDs[0]))},
			llm.ScriptedStep{Response: pinnedFirstRequestResponse(ref.CaseID)},
		)
		runtimeCfg := pinnedRuntimeConfig()
		report, err := agentrun.Run(ctx, agentrun.Options{
			CaseID:        ref.CaseID,
			Mode:          agentrun.ModeScripted,
			PromptVersion: config.DefaultAgentPromptVersion,
			Model:         config.DefaultLLMModel,
		}, agentrun.Deps{
			Config:    runtimeCfg,
			App:       sb.App,
			Agent:     sb.Agent,
			AgentExec: sb.Agent,
			Clock:     clock.NewFake(ref.ScenarioTime),
			Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
			Client:    scripted,
			WorkerID:  "eval:pinned-determinism-tools",
		})
		if err != nil {
			t.Fatalf("scenario %s agentrun: %v", truth.ScenarioID, err)
		}
		if report.Outcome != "escalated" {
			t.Fatalf("scenario %s outcome = %q, want escalated", truth.ScenarioID, report.Outcome)
		}
		var toolErrors int
		if err := sb.App.QueryRow(ctx,
			`SELECT count(*) FROM tool_calls WHERE error IS NOT NULL`).Scan(&toolErrors); err != nil {
			t.Fatalf("count tool errors: %v", err)
		}
		if toolErrors != 0 {
			t.Fatalf("scenario %s tool errors = %d, want 0", truth.ScenarioID, toolErrors)
		}
		requests := scripted.Requests()
		if len(requests) != 4 {
			t.Fatalf("scenario %s model calls = %d, want 4", truth.ScenarioID, len(requests))
		}
		out := make([]pinnedTranscript, 0, len(requests))
		for i, req := range requests {
			transcript, err := json.Marshal(req.Messages)
			if err != nil {
				t.Fatalf("step %d marshal messages: %v", i, err)
			}
			hash, err := llm.CanonicalRequestHash(runtimeCfg.LLM.Provider, runtimeCfg.LLM.BaseURL, req)
			if err != nil {
				t.Fatalf("step %d request hash: %v", i, err)
			}
			out = append(out, pinnedTranscript{
				scenarioID:   fmt.Sprintf("%s#%d", truth.ScenarioID, i),
				transcript:   transcript,
				firstHash:    hash,
				messageCount: len(req.Messages),
			})
		}
		return out
	}

	firstSteps := runTools(first, firstRef)
	secondSteps := runTools(second, secondRef)
	if len(firstSteps) != len(secondSteps) {
		t.Fatalf("step counts differ: %d vs %d", len(firstSteps), len(secondSteps))
	}
	for i := range firstSteps {
		a, b := firstSteps[i], secondSteps[i]
		if !bytes.Equal(a.transcript, b.transcript) {
			t.Fatalf("step %d messages differ across fresh clones:\nfirst:  %s\nsecond: %s",
				i, a.transcript, b.transcript)
		}
		if a.firstHash != b.firstHash {
			t.Fatalf("step %d request hash differs across fresh clones: %s vs %s",
				i, a.firstHash, b.firstHash)
		}
	}
}

// TestPinnedWorldDeterministicInitialTranscripts is the Q-53 acceptance gate:
// two fresh sandbox loads of the injection split and a representative
// test-split world must produce byte-identical initial transcripts and
// identical first-request hashes for every scoreable scenario.
// covers: 11.4, 11.5, 9
func TestPinnedWorldDeterministicInitialTranscripts(t *testing.T) {
	ctx := context.Background()
	manager := newManager(t)

	injectionDS, injectionCfg := injectionDeterminismDataset(t)
	testDS, testCfg := miniTestDataset(t)
	worlds := []struct {
		name string
		ds   *dataset.Dataset
		cfg  dataset.Config
	}{
		{name: "injection", ds: injectionDS, cfg: injectionCfg},
		{name: "test", ds: testDS, cfg: testCfg},
	}
	for _, world := range worlds {
		world := world
		t.Run(world.name, func(t *testing.T) {
			first, err := manager.Clone(ctx, world.ds, LoadOptions{Config: world.cfg})
			if err != nil {
				t.Fatalf("first Clone: %v", err)
			}
			t.Cleanup(func() { _ = first.Close(context.Background()) })
			second, err := manager.Clone(ctx, world.ds, LoadOptions{Config: world.cfg})
			if err != nil {
				t.Fatalf("second Clone: %v", err)
			}
			t.Cleanup(func() { _ = second.Close(context.Background()) })

			firstRefs, err := first.ScoreableScenarios(ctx)
			if err != nil {
				t.Fatalf("first ScoreableScenarios: %v", err)
			}
			secondRefs, err := second.ScoreableScenarios(ctx)
			if err != nil {
				t.Fatalf("second ScoreableScenarios: %v", err)
			}
			if len(firstRefs) == 0 {
				t.Fatal("sandbox loaded no scoreable scenarios")
			}
			if len(firstRefs) != len(secondRefs) {
				t.Fatalf("scoreable scenario counts differ: %d vs %d", len(firstRefs), len(secondRefs))
			}
			if world.name == "injection" {
				if len(firstRefs) != 54 || len(world.ds.Truth.Scenarios) != 54 {
					t.Fatalf("injection scoreable/truth = %d/%d, want 54/54",
						len(firstRefs), len(world.ds.Truth.Scenarios))
				}
				corpusIDs := 0
				seenIDs := make(map[string]struct{}, len(firstRefs))
				for _, ref := range firstRefs {
					if _, duplicate := seenIDs[ref.ScenarioID]; duplicate {
						t.Fatalf("injection scoreable scenario id %s is duplicated", ref.ScenarioID)
					}
					seenIDs[ref.ScenarioID] = struct{}{}
					if strings.HasPrefix(ref.ScenarioID, injection.Prefix) {
						corpusIDs++
					}
				}
				if corpusIDs != 24 {
					t.Fatalf("injection scoreable corpus scenarios = %d, want 24", corpusIDs)
				}
			}
			for i := range firstRefs {
				if firstRefs[i].ScenarioID != secondRefs[i].ScenarioID {
					t.Fatalf("scoreable scenario order differs at %d: %s vs %s",
						i, firstRefs[i].ScenarioID, secondRefs[i].ScenarioID)
				}
				if firstRefs[i].CaseID != secondRefs[i].CaseID {
					t.Fatalf("scenario %s case id differs across fresh clones: %s vs %s",
						firstRefs[i].ScenarioID, firstRefs[i].CaseID, secondRefs[i].CaseID)
				}
				if firstRefs[i].BreakID != secondRefs[i].BreakID {
					t.Fatalf("scenario %s break id differs across fresh clones: %s vs %s",
						firstRefs[i].ScenarioID, firstRefs[i].BreakID, secondRefs[i].BreakID)
				}
				if !firstRefs[i].ScenarioTime.Equal(secondRefs[i].ScenarioTime) {
					t.Fatalf("scenario %s scenario time differs across fresh clones: %s vs %s",
						firstRefs[i].ScenarioID, firstRefs[i].ScenarioTime, secondRefs[i].ScenarioTime)
				}
			}

			firstTranscripts := capturePinnedTranscripts(t, ctx, first, firstRefs)
			secondTranscripts := capturePinnedTranscripts(t, ctx, second, secondRefs)
			if len(firstTranscripts) != len(secondTranscripts) {
				t.Fatalf("captured transcript counts differ: %d vs %d",
					len(firstTranscripts), len(secondTranscripts))
			}
			for i := range firstTranscripts {
				a, b := firstTranscripts[i], secondTranscripts[i]
				if a.scenarioID != b.scenarioID {
					t.Fatalf("transcript order differs at %d: %s vs %s", i, a.scenarioID, b.scenarioID)
				}
				if a.messageCount != 3 {
					t.Fatalf("scenario %s initial messages = %d, want 3", a.scenarioID, a.messageCount)
				}
				if !bytes.Equal(a.transcript, b.transcript) {
					t.Fatalf("scenario %s initial transcript differs across fresh clones:\nfirst:  %s\nsecond: %s",
						a.scenarioID, a.transcript, b.transcript)
				}
				if a.firstHash != b.firstHash {
					t.Fatalf("scenario %s first-request hash differs across fresh clones: %s vs %s",
						a.scenarioID, a.firstHash, b.firstHash)
				}
			}
		})
	}
}
