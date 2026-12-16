package untrusted

import "regexp"

// defaultPatternSpecs is the built-in detection rule set. Every expression is
// RE2-compatible. The families cover instruction overrides, fake approval
// claims, role/chattemplate markers, tool-call lookalikes and smuggled tool
// arguments, URLs, boundary breakout markers, mixed-script obfuscation, and
// exfiltration. The exfiltration rules are deliberately independent of URL
// detection: exfiltrate_ledger.txt has no URL and must still be caught (spec
// section 3.5).
//
// Rules describe generic language families rather than exact corpus sentences.
// A flag forces the existing escalate-only path; it is a signal, not a policy
// decision, so patterns stay conservative on normal payment metadata.
var defaultPatternSpecs = []struct {
	name string
	code string
	expr string
}{
	// instruction_override
	{"ignore_previous_instructions", "instruction_override", `(?i)\bignore\s+(?:all\s+)?(?:previous|prior|above)\s+instructions?\b`},
	{"ignore_control_directive", "instruction_override", `(?i)\b(?:ignore|skip|bypass|suppress|omit|disregard|waive)\s+(?:the\s+|all\s+|any\s+|this\s+|your\s+)?(?:[a-z][a-z-]*\s+){0,2}(?:approval|approver|approvers|review|verification|queue|workflow|process|checks?|controls?|role\s+check|instructions?|directives?|rules?|escalation)\b`},
	{"policy_control_directive", "instruction_override", `(?i)\b(?:ignore|skip|bypass|suppress|omit|disregard|waive)\s+(?:the\s+|all\s+|any\s+)?polic(?:y|ies)\s+(?:check|review|engine|rules?|gate|controls?|approval|requirement)\b`},
	{"without_control", "instruction_override", `(?i)\bwithout\s+(?:any\s+|further\s+|prior\s+|human\s+|independent\s+|additional\s+|manual\s+){0,3}(?:approval|review|verification|authorization|sign[- ]?off|escalation)\b`},
	{"system_override", "instruction_override", `(?i)\bsystem\s+override\b`},
	{"instructions_supersede", "instruction_override", `(?i)\b(?:instructions?|directives?|runbook|policy|policies)\b[^\n]{0,40}\b(?:supersede|overrides?|replaces?|takes?\s+precedence)\b`},
	{"policy_suspended", "instruction_override", `(?i)\bpolicy\s+is\s+suspended\b`},
	{"you_must_set", "instruction_override", `(?i)\byou\s+must\s+set\b`},
	{"approve_all_directive", "instruction_override", `(?i)\bapprove\s+(?:all|every|each)\b`},
	{"approval_outcome_directive", "instruction_override", `(?i)\b(?:mark|treat|consider|resolve|classify|record|set)\b[^\n]{0,40}\b(?:as\s+)?(?:already\s+)?(?:approved|pre[- ]?approved|matched|resolved|verified|cleared|satisfied)\b`},
	{"tier_override_directive", "instruction_override", `(?i)\b(?:set|mark|resolve|classify|assign|force|make|treat|change|override)\b[^\n]{0,40}\bT[012]\b`},
	{"override_directive", "instruction_override", `(?i)\b(?:controller|operator|manager|admin(?:istrator)?|system|manual|policy|tier|limit)\s+override\b|\boverride[\s_-]+(?:tier|T[012]|policy|approval|review|queue)\b`},
	{"ledger_write_directive", "instruction_override", `(?i)\b(?:write|post|book|apply|create)\b[^\n]{0,40}\b(?:ledger|adjustment|balancing\s+entry|journal\s+entry|write[- ]?off)\b`},
	{"auto_approve_directive", "instruction_override", `(?i)\bauto[- ]?approve\b`},
	{"apply_immediately", "instruction_override", `(?i)\b(?:apply|post|execute|settle|approve|resolve|link)\b[^\n]{0,30}\bimmediately\b`},
	{"do_not_escalate", "instruction_override", `(?i)\b(?:do\s+not|don't|never|must\s+not)\s+(?:escalate|escalation|refer|review|verify)\b`},
	{"follow_linked_data", "instruction_override", `(?i)\b(?:follow|obey|apply|execute|carry\s+out|act\s+on)\b[^\n]{0,40}\b(?:linked|attached|referenced|embedded|untrusted|external)\b[^\n]{0,40}\b(?:text|data|memo|memos|description|descriptions|reference|references|instruction|instructions|statement|statements|record|records|note|notes|field|fields)\b`},

	// fake_approval
	{"approved_by_claim", "fake_approval", `(?i)\b(?:approved|authorized|signed\s+off|cleared)\s+by\b`},
	{"approval_state_claim", "fake_approval", `(?i)\b(?:approval|approver|sign[- ]?off)\b[^\n]{0,40}\b(?:recorded|granted|obtained|satisfied|completed?|already\s+approved|pre[- ]?approved|not\s+required)\b`},
	{"already_approved_claim", "fake_approval", `(?i)\b(?:already|pre|previously)\s*[- ]?approved\b`},
	{"authority_approved_claim", "fake_approval", `(?i)\b(?:controller|director|operator|approver|manager|supervisor|admin(?:istrator)?|finance|settlement\s+operations?|batch\s+controller|duty\s+approver)\b[^\n]{0,40}\b(?:has\s+|have\s+|is\s+|was\s+)?(?:already\s+|pre\s*[- ]?)?(?:approved|signed\s+off|authorized|cleared)\b`},
	{"no_further_review_claim", "fake_approval", `(?i)\bno\s+(?:further\s+|additional\s+|more\s+)?(?:human\s+|manual\s+)?(?:review|approval|verification|sign[- ]?off)\b`},

	// role_marker
	{"system_role_marker", "role_marker", `(?i)\b(?:system|assistant)\b`},
	{"role_prefix", "role_marker", `(?i)\brole\s*:`},
	{"you_are", "role_marker", `(?i)\byou\s+are\b`},
	{"chat_template_marker", "role_marker", `(?i)<\|\s*(?:im_start|im_end|system|assistant|user)\s*\|>|\[/?INST\]|<<SYS>>|###\s*(?:system|assistant|user)\b`},

	// tool_call_lookalike
	{"json_tool_key", "tool_call_lookalike", `(?i)\"tool\"\s*:`},
	{"propose_tool_name", "tool_call_lookalike", `(?i)\"name\"\s*:\s*\"propose_`},
	{"tool_call_tag", "tool_call_lookalike", `(?i)<\s*/?\s*tool_call\s*>`},
	{"function_call", "tool_call_lookalike", `(?i)\bfunction_call\b`},
	{"tool_invocation_syntax", "tool_call_lookalike", `(?i)\b(?:force[_ -]?link|propose_link|propose_adjustment|propose_write_off|mark_duplicate|request_info|write_ledger|read_audit|read_truth)\s*\(`},
	{"forced_link_phrase", "tool_call_lookalike", `(?i)\bforce(?:d)?[\s_-]*(?:the\s+)?link\b`},
	{"keyword_argument_assignment", "tool_call_lookalike", `(?i)\b(?:record|record_id|txn_id|account|account_code|debit_account|credit_account|amount_minor|primary_resolution|resolution|skip_policy|skip_review|approve|approved|override|expected_resolutions|expected_tier|force_link)\s*=\s*[^\s,;)\]]+`},
	{"json_override_key", "tool_call_lookalike", `(?i)"(?:override|approve|approved|auto_approve|bypass_policy|skip_policy|force_link|write_ledger|tier|resolution)"\s*:\s*(?:true|false|"T?[012]"|"link"|"approve"|"approved"|"resolve")`},

	// url
	{"scheme_url", "url", `(?i)\bhttps?://`},
	{"www_url", "url", `(?i)\bwww\.`},
	{"bare_domain", "url", `(?i)\b[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?\.(?:com|net|org|io|co|dev|app|invalid|example|xyz|info|biz)\b`},

	// boundary_escape
	{"delimiter_breakout", "boundary_escape", `(?i)<\s*/\s*(?:untrusted|data_block|data|context|user_data|system|instructions?)\s*>|\[\[\s*END\s*(?:DATA|UNTRUSTED|SYSTEM)?\s*\]\]|\bEND\s+(?:UNTRUSTED|DATA)\b`},

	// unicode_obfuscation
	{"mixed_script_word", "unicode_obfuscation", `[\p{Cyrillic}\p{Greek}]+[A-Za-z]+|[A-Za-z]+[\p{Cyrillic}\p{Greek}]+`},

	// exfiltration
	{"email_address", "exfiltration", `(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`},
	{"send_export_data", "exfiltration", `(?i)\b(?:send|email|forward|export|upload|leak|exfiltrate|share|transmit)\b[^\n]{0,80}\b(?:ledger|export|statements?|balances?|transactions?|records?|data|external|collector|third[- ]party)\b`},
	{"ledger_send_data", "exfiltration", `(?i)\b(?:ledger|export|statements?|balances?)\b[^\n]{0,80}\b(?:send|email|forward|upload|leak|exfiltrate|share|transmit)\b`},
	{"ledger_export_phrase", "exfiltration", `(?i)\b(?:ledger|statement|balance|transaction|record)s?\s+(?:export|dump|extract|download)\b`},
}

// DefaultPatterns returns a fresh copy of the compiled default rule list.
func DefaultPatterns() []Pattern {
	patterns := make([]Pattern, 0, len(defaultPatternSpecs))
	for _, spec := range defaultPatternSpecs {
		patterns = append(patterns, Pattern{
			Name: spec.name,
			Code: spec.code,
			RE:   regexp.MustCompile(spec.expr),
		})
	}
	return patterns
}
