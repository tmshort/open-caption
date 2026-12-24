# 09 — Decisions and Open Questions

All original questions are resolved. Each row records the decision and the docs
that reflect it. Add new questions at the bottom.

## Resolved

| # | Question | Decision | Docs |
|---|----------|----------|------|
| Q1 | Setup and Operator: one app or separate URLs? | Separate: `/admin` (setup) and `/operator` (live) | 04, 05 |
| Q2 | Caption granularity? | One show file line = one cue; long lines wrap; the author splits lines to match the performance style. No auto-splitting | 03 |
| Q3 | HTTP vs HTTPS? | Support both side by side, no redirect. ACME/Let's Encrypt is built as an option (DNS-01; doc 10) | 01 (REQ-006), 06 |
| Q4 | Authentication? | Separate passwords for `/admin` and `/operator`, a `sha256:` (or `sha512:`) digest in `config.yaml` (plain text and `sha1:` are refused at start-up), login form + session cookie, **no HTTP Basic auth**. Config generated on first run with random passwords; admin session also opens `/operator` | 01, 02, 04 |
| Q5 | SVG? | Not supported. PNG/JPG/GIF/WebP; browser scales; server doesn't rescale. Mitigations: prefetch upcoming images, warn on files > 1 MB | 04, 05, 06 |
| Q6 | Audience scrollback? | Rolling, dimmed with age, bounded (200) | 02, 05 |
| Q7 | Edit show file during a live show? | Allowed with confirmation; cursor kept by index, warn if cue count changes | 01 (REQ-052), 05 |
| Q8 | Per-character colors? | Optional; default theme is pure black/white, high contrast, no speaker colors | 01 (REQ-045), 03, 05 |
| Q9 | Show file formats? | Markdown only (`.md`; `.txt` parsed identically). No embedded HTML. Headings ignored for now (reserved) | 01 (REQ-020/022), 03 |
| Q10 | Pre-show behavior? | A **loop** (mixed images/text, per-item duration, default from config). A loop as the first cue auto-starts on activation; any other loop starts on NEXT. STOP (Shift+Q) → blank screen; NEXT (Space) → cue after the loop | 01 (REQ-025/030), 02, 03, 05 |
| Q11 | Ports; languages? | Try 80/443, fall back to 8080/8443 with a warning; all settings in `config.yaml`. Multi-language: one identical-structure show file per language, `[language: xx]` first (built) | 01 (REQ-005/026), 02, 03, 06 |
| Q12 | Guest network reachability? | A requirement of the venue's guest network (documented as a prerequisite) | 06 |
| Q13 | License? | Apache-2.0 (`LICENSE` added) | 01 (REQ-007) |
| Q14 | Language selection UX? (built) | Auto-detect from `Accept-Language`; otherwise default `en`; a picker (shown only with >1 language) navigates to `/?lang=xx`, so the URL form also works | 01, 02, 03, 04, 05 |
| Q16 | Comment syntax? | `<!-- … -->` for comments (never shown); `[note: text]` for operator-visible, audience-hidden notes; `#` reserved for future headings (ignored with an info diagnostic) | 01, 03 |
| Q15 | Restarting a stopped loop? | No restart button: Back "backs into" the loop and restarts it from item 0 | 02, 03, 05 |
| Q17 | Should Setup/operator be restricted by default? | Setup yes, the operator page no: `access.admin_allow` defaults to `[localhost]` (the start-up warning for an open Setup is correct, so the default no longer triggers it); `operator_allow` stays open, since the operator is normally on another computer. To use Setup from another computer, add its address to `admin_allow` | 01 (REQ-055), 02, 06 |
| Q18 | How do languages stay in step? | One engine and hub per language, driven together by the operator's commands; a drifting language is re-synced; structure is checked cue by cue and a mismatched translation is held back | 02, 03 |
| Q19 | Keep logins across a restart? | Yes: hashed sessions on disk, dropped when a password changes | 02 (REQ-058) |
| Q20 | Archive shows? | Built: `archived: yes` in the show file; Archive/Restore/Delete in Setup | 05 |
| Q21 | Hidden-video fallback to keep iPhones awake? | Built (silent looping video where the Wake Lock API is missing); untested on real iPhones. The Auto-Lock tip remains for when the video cannot start | 01 (REQ-043) |
| Q22 | Log levels? | Built: `log.level` / `--log-level` (debug, info, warn, error) | 01 (REQ-061) |
| Q23 | Where is a show's configuration stored? | In its show file (`[settings]` block), layered over `config.yaml` defaults over built-in values; environment settings stay in `config.yaml`. "Script" is now called the **show file** everywhere; there is no separate show metadata file | 01 (REQ-008), 02, 03 |

## Open

- **Real devices:** the automated tests run in desktop Chrome (the browser end-to-end test also runs on Linux, macOS and Windows in CI). Some testing on real devices has been done by hand, but it is not recorded against the acceptance checklist; the keep-awake video in particular is not known to be tested on real iPhones and Android phones. A rehearsal on the oldest phones, tablets and computers you expect, on the real WiFi, is the main remaining risk (see the acceptance checklist).
- **Browser floor:** now defined and enforced in code (doc 01, REQ-042: audience about iOS 12 / Chrome 66, Setup and operator about iOS 14.1 / Chrome 87; `<dialog>` is filled in; older browsers get a plain message), but derived from the features used, not from testing old devices.
- **Passwords are stored as `sha256:` digests** by Setup and by the first run (Q4); a plain-text or `sha1:` password in `config.yaml` (the form of versions up to 0.8) stops the program at start-up with a message naming the setting and `--hash-password`, and Setup cannot show a password.
- **Release packaging:** releases are plain archives made by GoReleaser from a `v*` tag (`docs/releasing.md`); no signed or notarized builds, installers or auto-update, by decision. The README and release notes explain the macOS and Windows warnings.
- **Accessibility:** an automated audit (axe-core, contrast, reflow, keyboard focus) now passes on every page, in both colour schemes (doc 07). Testing with real screen readers and forced-colors modes has not been done.
