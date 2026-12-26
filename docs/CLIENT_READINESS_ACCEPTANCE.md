# NetRunner Wave 0 / NR17 Client Readiness Evidence Plan

> **Planning only.** This document defines evidence to collect; it is not a compatibility report, implementation authorization, test result, or NR17 sign-off.

Updated: 2026-12-25. Repository evidence below is pinned to master commit `f9935b0d66db22f8ea264fa2d5fc86020254504a` unless a different revision is stated.

## Purpose and boundaries

NR17 is the final gate for protocol conformance and third-party client interoperability. Keep these evidence types separate:

1. the pinned protocol contract and endpoint classification;
2. route registration;
3. handler/service behavior and security tests;
4. an actual journey through a named client at an observed version.

A generated coverage row, route, unit test, or successful HTTP response does not establish the other evidence types. The server's standard `/rest` surface remains distinct from NETRUNNER's versioned management API; see [Client/server contract](CLIENT_SERVER_CONTRACT.md).

Use the owner-approved OpenSubsonic 1.16.1 artifact pin, raw-byte SHA-256 `fe32e867ac61b0c3d3223dfbdf8d8319070b4cdabd08d964fec7882ccdac9463`. Do not substitute a live schema whose bytes do not match this pin, hand-edit the generated endpoint inventory, or claim a byte-for-byte comparison unless the exact pinned bytes are available and hashed. The current generated [coverage matrix](OPENSUBSONIC_COVERAGE.md) is an inventory input, not behavioral or client-compatibility evidence.

The approved 18-row test scope below consists of 17 third-party client candidates plus a separately reported Navidrome built-in server-UI comparison. It is not a ranking or a statement that every client supports every feature. Proposed versions are targets to verify, not installed or tested versions. Actual client/server versions, auth modes, extension support, feature support, and journeys remain unknown until directly recorded. Do not add candidates or infer a client's auth mode from server support. Navidrome `0.66.0` is a proposed **server** target only; it is not a client-version or compatibility result.

## Evidence record required for every claimed row

Record the exact server commit and observed server version; client product, platform, and observed version; fixture and relevant configuration; auth mode actually used; advertised or requested extensions; the operation or UI action; expected and observed request/response or state; error and limitation; test command or journey steps; and a redacted artifact location. Keep credentials, private library paths, and unrelated user data out of artifacts.

A row without a named-client journey remains a client-evidence gap even if protocol tests pass. A client that does not expose the feature should be recorded as “not supported” or “not evidenced,” with its source and date—not as a pass. Use isolated fixtures and bounded waits; do not mutate shared E2E state.

## Approved test-scope entries — client candidates and separate server UI comparison

Product links below establish identity/platform reference only. They do not establish NetRunner compatibility or feature support. “Not specified” means no proposed version target was supplied.

| Platform | Candidate and product reference | Proposed version target |
|---|---|---|
| Android | [Symfonium](https://symfonium.app/) | 15.1.0 |
| Android | [Tempus](https://github.com/eddyizm/tempus/) ([project site](https://eddyizm.github.io/tempus/)) | 4.34.0 |
| Android | [Ultrasonic](https://gitlab.com/ultrasonic/ultrasonic) | 4.9.0 |
| Android | [Substreamer](https://play.google.com/store/apps/details?id=com.ghenry22.substream2) ([upstream](https://github.com/ghenry22/substreamer/)) | Not specified |
| Android | [DSub2000](https://github.com/paroj/DSub2000/) | Not specified |
| iOS/iPadOS | [Amperfy](https://github.com/BLeeEZ/amperfy) ([App Store](https://apps.apple.com/us/app/amperfy-music/id1530145038)) | 2.1.1 |
| iOS/iPadOS | [play:Sub](https://apps.apple.com/us/app/play-sub-music-streamer/id955329386) | Not specified |
| iOS/iPadOS | [Substreamer](https://apps.apple.com/us/app/substreamer/id1012991665) ([upstream](https://github.com/ghenry22/substreamer/)) | Not specified |
| iOS/iPadOS | [Arpeggi](https://apps.apple.com/us/app/arpeggi/id6503619183) ([upstream](https://github.com/argie-w/Arpeggi-App)) | Not specified |
| iOS/iPadOS | [Cassette](https://getcassette.app/) ([upstream](https://github.com/CassetteLab/cassette); [App Store](https://apps.apple.com/us/app/cassette-navidrome-client/id6763873806)) | Not specified |
| Desktop | [Feishin](https://github.com/jeffvli/feishin/) ([project site](https://feishin.net/)) | 1.17.0 |
| Desktop | [Supersonic](https://github.com/supersonic-app/supersonic/) | Not specified |
| Desktop | [Tauon](https://github.com/Taiko2k/Tauon/) ([Subsonic manual](https://tauonmusicbox.rocks/manual/subsonic/)) | Not specified |
| Desktop | [Psysonic](https://github.com/Psysonic/psysonic) | Not specified |
| Desktop (macOS) | [Submariner](https://github.com/SubmarinerApp/Submariner) ([project site](https://submarinerapp.com/)) | Not specified |
| Web (server/UI comparison) | [Navidrome built-in UI](https://www.navidrome.org/docs/overview/) — a separately reported server-hosted UI comparison, not a third-party client candidate | Server target `0.66.0` only; actual version unobserved |
| Web | [Feishin web](https://feishin.vercel.app/) ([upstream](https://github.com/jeffvli/feishin/)) | Not specified |
| Web | [Airsonic Refix](https://github.com/tamland/airsonic-refix/) | Not specified |

The approved 18-row inventory is exactly 5 Android, 5 iOS/iPadOS, 5 desktop, and 3 web-surface entries: 17 third-party client candidates plus the separate Navidrome UI comparison. Do not count that comparison as a client interoperability journey. No comparative tests support ranking them. At test time, record the actual product/version/platform, auth configuration, extensions and relevant feature support, journey, observed outcome, and artifact. The matrix itself says nothing about which client supports downloads, transcoding, podcasts, jukebox, or scan.

## Endpoint-family evidence gates

Issue states and relations were checked in Linear on 2026-12-25. Refresh them before accepting a row or changing sequencing; this table is not a state transition.

| Family | Current owner/gate | Required server evidence | Required client evidence |
|---|---|---|---|
| Original-media download: `/rest/download` | NR07 implements; NR19 / [DJI-580](https://linear.app/djinnet/issue/DJI-580/nr19-verify-standard-download-delivery-and-resumable-media-access) verifies. Backlog; blocks NR17. | Prove original-byte delivery and integrity; normal and ranged/partial responses; resume offsets and headers; invalid/unsatisfiable ranges; missing media; auth/permission boundaries; protocol errors. Keep implementation ownership separate from acceptance ownership. | Select only a client whose exact version is shown to support download. Capture the action/request, status, bytes, and limitations. No journey is claimed by this plan. |
| Protocol transcoding: `getTranscodeDecision`, `getTranscodeStream` | NR20 / [DJI-581](https://linear.app/djinnet/issue/DJI-581/nr20-verify-protocol-transcoding-parameters-and-interoperability). Backlog; blocks NR17; gated by NR04, NR05, and NR07. | Check pinned parameters/defaults, bitrate/format/offset semantics, output/errors, authorization, capability discovery, resource bounds/cancellation, and honest failure behavior. | First verify exact-client support, then record the request and actual output. Candidate membership alone is not evidence. |
| Podcast channel/feed lifecycle | NR26a / [DJI-691](https://linear.app/djinnet/issue/DJI-691). Backlog; follows NR03. | Test safe fetch/redirect and parsing, create/refresh/delete, duplicate/invalid feeds, ownership, refresh state, and truthful failures. | Record a real setup/refresh journey only for a verified client workflow. |
| Podcast catalogue reads: `getPodcasts`, `getNewestPodcasts` | NR26b / [DJI-692](https://linear.app/djinnet/issue/DJI-692). Backlog; after DJI-691. | Test empty/populated catalogues, refresh visibility, ordering/pagination where specified, fields, ownership, and protocol envelopes. | Capture exact client/version, browse steps, and observed result. |
| Podcast episode delivery/deletion | NR26c / [DJI-693](https://linear.app/djinnet/issue/DJI-693). Backlog; after DJI-691. | Test successful and failed episode download, ownership/authorization, storage lifecycle, deletion, and consistent errors/status. Do not infer this from `/rest/download`. | Record the named client, version/platform, account/auth configuration, episode steps, and observed result. |
| Podcast extension metadata: `getPodcastEpisode` | NR26d / [DJI-694](https://linear.app/djinnet/issue/DJI-694). Backlog; after DJI-691 and NR05 / DJI-565. | Verify truthful extension discovery before advertising; test metadata shape, unknown IDs, access/errors, and catalogue consistency. This is the NR26 child gated on NR05. | Exercise only with a verified client/version that advertises or requests the extension. |
| Chat: `getChatMessages`, `addChatMessage` | NR27 / [DJI-621](https://linear.app/djinnet/issue/DJI-621/nr27-record-subsonic-server-chat-as-deliberately-unsupported) is Done with the approved unsupported disposition; no current NR17 blocker relation. | Preserve the reasoned unsupported status in coverage/readiness records; do not advertise the feature or imply success through a stub. Recheck relations if the disposition changes. | Not applicable as a supported journey. Record as deliberately unsupported with its reason, not as a pass. |
| Jukebox: `jukeboxControl` | NR28 / [DJI-622](https://linear.app/djinnet/issue/DJI-622/nr28-implement-jukebox-control). Backlog; blocks NR17. | Verify pinned commands, real playback-state change, invalid/unavailable behavior, authorization, and truthful snapshots—or obtain an explicit unsupported disposition. | For a verified candidate exposing controls, record command and before/after state; otherwise keep the gap explicit. |
| Library scan: `startScan` | [DJI-690](https://linear.app/djinnet/issue/DJI-690/make-subsonic-startscan-trigger-a-real-library-rescan) is a separate Wave 0 item and blocks NR17; Linear records prerequisites NR02/DJI-561, NR03/DJI-563, and NR04/DJI-564. | Use the [DJI-690 evidence package](DJI-690_STARTSCAN_EVIDENCE.md). A route, idle `scanStatus`, or HTTP success alone is not scan evidence. | Claim a journey only when the exact client action is tied to an observed scan job/state transition. No journey is claimed. |

## Current DJI-690 source finding

At the recorded master commit, [`StartScan`](https://github.com/pvnkmnk/djinn-netrunner/blob/f9935b0d66db22f8ea264fa2d5fc86020254504a/backend/internal/api/subsonic.go#L1634-L1639) delegates to `GetScanStatus`; its comment says the handler does not yet trigger a job. [`TestSubsonic_StartScan`](https://github.com/pvnkmnk/djinn-netrunner/blob/f9935b0d66db22f8ea264fa2d5fc86020254504a/backend/internal/api/subsonic_test.go#L714-L733) asserts HTTP 200, `status="ok"`, and `scanning="false"`. This is source/test evidence of the false-success gap, not a live-stack run, a queued scan, or an acceptance pass. The generated coverage row currently says `impl`; its route/test listing does not override the behavior evidence. Neither that inventory marker nor route registration makes `/rest/startScan` a supported behavior or client journey in this plan. Do not hand-edit the generated inventory to resolve that mismatch.

## Acceptance boundary

NR17 remains a final audit after the feature-specific implementation and evidence gates are resolved. This document does not authorize changes to the token/salt formula, client auth defaults, `/rest/startScan`, or other endpoint behavior. In particular, the approved client matrix remains untested absent direct evidence; proposed version targets are not observations.
