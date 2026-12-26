# DJI-690 `/rest/startScan` Evidence Package

> **Planning only.** This package defines evidence for the standard Subsonic/OpenSubsonic endpoint. It is not an implementation, deployment, test result, or decision to close the issue.

Updated: 2026-12-25. The current source snapshot cited here is master `f9935b0d66db22f8ea264fa2d5fc86020254504a`.

## Scope and dependencies

[DJI-690](https://linear.app/djinnet/issue/DJI-690/make-subsonic-startscan-trigger-a-real-library-rescan) concerns standard `/rest/startScan`. It is separate from NR14's versioned management scan API, even if both surfaces later reuse a scan service. Linear currently lists NR02 / [DJI-561](https://linear.app/djinnet/issue/DJI-561/nr02-define-protocol-conformant-listening-and-versioned-management), NR03 / [DJI-563](https://linear.app/djinnet/issue/DJI-563), and NR04 / [DJI-564](https://linear.app/djinnet/issue/DJI-564) as prerequisites. DJI-690 remains a Wave 0 / NR17 gate. This evidence plan does not change issue states or dependency relations.

## Contract to prove

The [official OpenSubsonic `startScan` documentation](https://opensubsonic.netlify.app/docs/endpoints/startscan/) describes an operation that initiates a media-library rescan, takes no extra parameters, and returns a `subsonic-response` containing `scanStatus` on success. Use the owner-approved OpenSubsonic 1.16.1 artifact pin, raw-byte SHA-256 `fe32e867ac61b0c3d3223dfbdf8d8319070b4cdabd08d964fec7882ccdac9463`, for protocol details. Verify method, auth, ownership, encoding, and error semantics against those exact bytes and the server's actual policy when finalizing tests. A successful HTTP response is not proof that work was queued; returned status must truthfully reflect server state.

## Current code evidence

At master `f9935b0d66db22f8ea264fa2d5fc86020254504a`, [`SubsonicHandler.StartScan`](https://github.com/pvnkmnk/djinn-netrunner/blob/f9935b0d66db22f8ea264fa2d5fc86020254504a/backend/internal/api/subsonic.go#L1634-L1639) delegates to `GetScanStatus` and its comment says a real implementation would trigger a scan job. [`TestSubsonic_StartScan`](https://github.com/pvnkmnk/djinn-netrunner/blob/f9935b0d66db22f8ea264fa2d5fc86020254504a/backend/internal/api/subsonic_test.go#L714-L733) checks HTTP 200, `status="ok"`, and `scanning="false"`. This confirms the test currently accepts idle success; it does not prove enqueue behavior or a real scan. The package did not run that test or a client journey.

The generated [coverage matrix](OPENSUBSONIC_COVERAGE.md) labels `startScan` as `impl`; that route/test inventory is not behavior or conformance proof. The matrix is generated and must not be hand-edited. Reconcile its status only through the project's pinned-artifact generation process and the appropriate issue gates. Neither that inventory marker nor route registration makes `/rest/startScan` a supported behavior or client journey; this package claims no journey.

## Required evidence bundle

### 1. Source and fixture record

- Record exact NetRunner commit, observed server version, handler/route, safe enqueue path reused, scan service/job implementation called, and fixture identity.
- Record only configuration that affects scan scheduling/ownership. Use isolated fixtures and bounded waits; do not change shared E2E state.
- Capture a redacted request/response plus correlated job/state evidence. Exclude credentials, private library paths, and unrelated user data.

### 2. Isolated protocol and service tests

- **Idle to queued/running:** with valid authorization and an available fixture library, prove the established safe enqueue path was called and the associated job/state changed. Assert `scanStatus` against observed state—not merely HTTP success.
- **Already running:** define safe repeat-request behavior and return an honest current status without misleading or duplicate work.
- **Concurrent idle requests:** synchronize at least two authorized requests for the same fixture library at idle and exercise the enqueue race. Record the approved concurrency behavior and assert that job count/state and each response match it. If the approved behavior requires coalescing, prove duplicate requests do not create multiple scan jobs at the enqueue boundary; do not assume a specific locking mechanism or create a parallel scan path.
- **Unavailable:** prove a scan that cannot start returns an honest protocol error/status; it must not return idle-success that implies work began.
- **Authentication and ownership:** derive expected policy from the pinned protocol contract and server ownership model, then test allowed and denied cases as applicable, including the standard protocol error envelope.
- **Encoding and method semantics:** cover applicable XML/JSON response forms and GET/POST behavior from the pinned artifact; assert the `subsonic-response` envelope and `scanStatus` shape.
- **State transitions:** use bounded deterministic waits and capture enough timeline evidence to distinguish queued, running, completed, already-running, and unavailable outcomes without timing luck.

### 3. Separate named-client journey

Select a candidate only after verifying that its exact version exposes or sends a scan request. Record product/version, platform, actual server version/commit, redacted auth/configuration, extension discovery if relevant, user action/request, expected result, observed job/state transition, limitations, and artifact location. If the client does not expose the action or the operation is not evidenced, record “not supported” or “not evidenced” and keep the journey gap open. The approved matrix is scope only; a headless server test is not a client journey.

## Review-ready checklist

A future review can assess implementation only when it has:

1. exact source, environment, fixture, and observed-version metadata;
2. isolated proof of safe enqueue plus truthful returned status;
3. already-running and unavailable behavior;
4. applicable auth/ownership and protocol-envelope coverage;
5. sanitized request/response and correlated scan-job/state artifacts; and
6. for any claimed client journey, exact client/server versions, configuration, steps, and observed outcome.

At review, recommend implement, defer, or explicitly unsupported with the reason. Missing evidence remains a gap. DJI-690 continues to block NR17 until the issue is implemented and tested or formally dispositioned. No disposition is made by this package.
