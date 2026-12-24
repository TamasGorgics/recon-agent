// Package redact provides the shared masking and detection helpers for
// FIN-60, FIN-61, and FIN-62.
//
// Masking is last-four only: LastFour, MaskText, MaskIBANs, MaskJSON, and
// MaskJSONBytes replace PANs and IBANs with "****" plus the final four digits
// or characters. MaskIBANs masks only mod-97-valid IBAN tokens and leaves PAN
// runs untouched. MaskText copies protected identifiers verbatim (UUIDs and
// 32+ hex trace IDs or hashes), after the same boundary rules as
// internal/casefile. It masks every separator-joined sequence of ASCII digit
// groups for which at least one non-overlapping Luhn-valid 13-19 digit window
// of whole groups exists (trailing window preferred, longest window for the
// same end), regardless of whether the sequence totals 13 or more than 19
// digits; a contiguous digit group longer than 19 digits is a boundary and is
// never part of a window. Everything else is left untouched: short or
// non-Luhn digit runs, separator-joined sequences with no Luhn-valid 13-19
// digit whole-group window, contiguous >19-digit groups, timestamps, amounts,
// currency codes, ledger account codes, and already masked values. A long
// separated numeric ID that contains such a window can therefore be partially
// over-masked; no raw full PAN is left in a masked sequence.
//
// Find reports what a log, trace, report, or dump scanner must flag: Luhn-valid
// 13-19 digit PANs and whole-group windows in separator-joined sequences (kind
// "pan") and the existing internal/llm secret classes (kind
// "secret:<class>"). Findings carry only 1-based line/column positions and
// masked values; full PANs and secrets are never returned.
//
// The package uses the standard library plus internal/llm (for the existing
// secret classes and RedactWithClasses classification) and is safe to import
// from internal/*, cmd/*, and tools/*.
package redact
