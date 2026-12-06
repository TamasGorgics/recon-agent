package periods

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/valuedate"
)

// storedBreakExternalRef is the breaks.external_refs JSON element shape.
type storedBreakExternalRef struct {
	Source         string `json:"source"`
	SourceRecordID string `json:"source_record_id"`
}

// checkProposals blocks a close when an active adjustment, write-off, or
// duplicate proposal has an executor value date inside the period. Link and
// request_info proposals never target a posting period. The value date uses
// the same shared helper as the executor: earliest break external date, else
// earliest cited ledger evidence date, else the injected clock's UTC today.
func (s *Service) checkProposals(ctx context.Context, q checkQueryer, period Period) ([]Blocker, error) {
	if s == nil || s.Clock == nil {
		return nil, errors.New("periods: check proposals requires a clock")
	}

	rows, err := q.Query(ctx,
		`SELECT id::text, case_id::text, type, status, evidence
		   FROM proposals
		  WHERE status IN ('pending_approval', 'approved')
		    AND type IN ('adjustment', 'write_off', 'duplicate')
		  ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("periods: list targeting proposals: %w", err)
	}

	type proposalRow struct {
		id       string
		caseID   string
		typ      string
		status   string
		evidence []byte
	}
	var proposals []proposalRow
	for rows.Next() {
		var proposal proposalRow
		if err := rows.Scan(&proposal.id, &proposal.caseID, &proposal.typ,
			&proposal.status, &proposal.evidence); err != nil {
			rows.Close()
			return nil, fmt.Errorf("periods: scan targeting proposal: %w", err)
		}
		proposals = append(proposals, proposal)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("periods: list targeting proposals: %w", err)
	}
	rows.Close()

	now := s.Clock.Now()
	var blockers []Blocker
	for _, proposal := range proposals {
		externalRefs, err := caseBreakExternalRefs(ctx, q, proposal.caseID)
		if err != nil {
			return nil, fmt.Errorf("periods: proposal %s break refs: %w", proposal.id, err)
		}
		valueDate, err := valuedate.Resolve(ctx, q, externalRefs, proposal.evidence, now)
		if err != nil {
			return nil, fmt.Errorf("periods: proposal %s value date: %w", proposal.id, err)
		}
		containingID, err := containingPeriodID(ctx, q, valueDate)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("periods: proposal %s containing period: %w", proposal.id, err)
		}
		if containingID != period.ID {
			continue
		}
		valueDateText := valueDate.UTC().Format(dateLayout)
		blockers = append(blockers, Blocker{
			Code: BlockerProposalActive,
			Message: fmt.Sprintf("proposal %s (%s, %s) targets period %s on %s",
				proposal.id, proposal.typ, proposal.status, period.ID, valueDateText),
			Details: map[string]any{
				"proposal_id": proposal.id,
				"type":        proposal.typ,
				"status":      proposal.status,
				"value_date":  valueDateText,
			},
		})
	}
	return blockers, nil
}

// caseBreakExternalRefs returns the canonical ext:<source>:<record id> refs of
// every break attached to the case, ordered by break id for deterministic
// output.
func caseBreakExternalRefs(ctx context.Context, q checkQueryer, caseID string) ([]string, error) {
	rows, err := q.Query(ctx,
		`SELECT b.external_refs
		   FROM case_breaks cb
		   JOIN breaks b ON b.id = cb.break_id
		  WHERE cb.case_id = $1::uuid
		  ORDER BY b.id`, caseID)
	if err != nil {
		return nil, fmt.Errorf("list case breaks: %w", err)
	}
	defer rows.Close()

	var refs []string
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan break external refs: %w", err)
		}
		var stored []storedBreakExternalRef
		if err := json.Unmarshal(raw, &stored); err != nil {
			return nil, fmt.Errorf("decode break external refs: %w", err)
		}
		for _, item := range stored {
			if item.Source == "" || item.SourceRecordID == "" {
				return nil, errors.New("break external ref is missing source or source_record_id")
			}
			refs = append(refs, "ext:"+item.Source+":"+item.SourceRecordID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list case breaks: %w", err)
	}
	return refs, nil
}

// containingPeriodID returns the most specific period containing date: latest
// start_date first, then earliest end_date, matching periods.Resolve.
func containingPeriodID(ctx context.Context, q checkQueryer, valueDate time.Time) (string, error) {
	var id string
	err := q.QueryRow(ctx,
		`SELECT id::text
		   FROM periods
		  WHERE start_date <= $1::date AND end_date >= $1::date
		  ORDER BY start_date DESC, end_date ASC
		  LIMIT 1`, valueDate).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
