# Services

| Service | RPCs |
|---|---|
| `RepoService` | Stable `Repo.id` (feature `repos.id`); `ListRepos`, `GetRepo`, `GetRepoTraffic` (read access; bot-excluded traffic, hourly/24h or daily/30d, visitor-day uniques, top 10 referring domains over 30d), `CreateRepo`, `UpdateRepo` (field mask, merge settings, rename via `new_name`; feature `repo.rename`), `DeleteRepo` |
| `GitService` | `ListRefs`, `GetTree`, `ListPaths`, `GetBlob` (streamed), `ListCommits`, `GetCommit` (structured diff), `ResolveRevision` |
| `TokenService` | `CreateToken` (secret shown once; with `repos.id`, unknown repositories return `not_found` and repository-limited tokens cannot create repositories by pushing), `ListTokens` (with `repos.id`, use `repos_restricted` even if `repos` is empty), `RevokeToken` |
| `MergeRequestService` | `CreateMergeRequest`, `EditMergeRequest` (present title/description fields only; `mr:write`; merged requests cannot be edited; feature `merge_requests.edit`), `ListMergeRequests`, `GetMergeRequest` (commits, diff, comments), `AddComment`, `EditComment`, `DeleteComment`, `ResolveComment`, `CloseMergeRequest`, `MarkReady`, `MergeMergeRequest` (modes fast-forward, squash, merge commit), `MarkRead`, `EnableAutoMerge`, `CancelAutoMerge` (merge by itself once a check passed on the head and all its runs are complete; setting `allow_auto_merge`, `MergeRequest.auto_merge`, events `MergeRequestAutoMergeEnabled` and `MergeRequestAutoMergeCancelled`, `MergeRequestMerged.auto`; feature `merge_requests.auto_merge`). Open merge requests carry `mergeability` (up to date, behind, conflict, or checking) and `Watch` publishes `MergeRequestMergeability` each time a result is settled for new branch tips (feature `merge_requests.mergeability`) |
| `IssueService` | `CreateIssue`, `EditIssue` (present title/body fields only; `issue:write`; pending issues cannot be edited; feature `issues.edit`), `ListIssues`, `GetIssue` (comments, merge requests naming the issue, history events, `closed_by_merge_request`), `AddIssueComment`, `CloseIssue`, `ResolveIssue`, `ReopenIssue`; owner only: `ListPendingIssues`, `ApproveIssue`, `RejectIssue`. States `OPEN`, `CLOSED`, `RESOLVED`; `ResolveIssue` needs `issue:write`. Features `issues`, `issues.links`, `issues.resolve`. Issues share numbers with merge requests |
| `AttachmentService` | `UploadAttachment` (client stream; requires repository read access and `repo:write`, `mr:write` or `issue:write` on the repository; feature `attachments`). Image URLs survive repository renames and require current repository read access |
| `SessionService` | `CreateLoginLink`, `SignOutEverywhere` (owner only) |
| `EventService` | `Watch` (streamed, resumable). Topics `home`, `repo:<name>` and `owner` (owner rights only). Events 17–21: `issue_opened`, `issue_closed`, `issue_reopened`, `issue_commented`, and `issue_submitted` (only on `owner`, no content). Event 22: `merge_request_mergeability`. Event 31: `issue_resolved`. Event 35: `repo_renamed` |
| `ServerService` | `GetVersion` (version and features), `GetSigningKey`, `RotateOIDCKey` (owner only) |
| `TrustedKeyService` | `ListTrustedKeys`, `AddTrustedKey` and `RemoveTrustedKey` (owner only). `Commit.verification` carries the result of the check (feature `commit_signatures`) |
| `RunService` | `ListRuns`, `GetRun`, `GetJob`, `GetJobLog` (streamed, follow), `ListAnnotations`, `GetStepSummaries`, `CancelRun`, `RerunRun`, `DispatchWorkflow`, `ListWorkflows`, `DisableWorkflow`, `EnableWorkflow`, `ListChecks`, `ListRunners`, `UpdateRunner` (priority; feature `ci.runners.priority`), `RemoveRunner` |
| `RunnerService` | `RegisterRunner`, `FetchJob` (long poll), `UpdateJob`, `AppendLog` (offset-idempotent), `Heartbeat`, `WatchJob` (cancel requests, streamed), `CompleteJob` (idempotent), `ResolveActions`, `UploadSummary` |
| `SecretService` | `SetSecret`, `ListSecrets` (names only), `DeleteSecret`. Scopes: instance, repository, environment |
| `VariableService` | `SetVariable`, `GetVariable`, `ListVariables`, `DeleteVariable`. Same scopes |
| `EnvironmentService` | `CreateEnvironment`, `ListEnvironments`, `DeleteEnvironment` |
| `ArtifactService` | `ListArtifacts`, `DownloadArtifact` (streamed, resumable), `DeleteArtifact` |
| `JobArtifactService` | `CreateJobArtifact`, `UploadJobArtifactBlock` (client stream), `CommitJobArtifact`, `FinalizeJobArtifact`, `ListJobArtifacts`, `DownloadJobArtifact` (streamed, resumable), `DeleteJobArtifact`. Scoped to the run of the job token |

## MirrorService

Servers implementing push mirrors advertise `mirror` in `GetVersionResponse.features`.
No new token scope is introduced.

| RPC | Access and behavior |
|---|---|
| `GetMirrorKey` | Non-anonymous caller; generates the public SSH key on first call. Without `ERMITE_SECRETS_KEY`, returns `failed_precondition` |
| `RotateMirrorKey` | Owner rights: admin token or a token with every scope and no repository or branch limits. Replaces the key immediately and returns the previous fingerprint |
| `GetMirrorConfig`, `SetMirrorConfig` | Owner rights. Set patches only present fields; invalid fields return `invalid_argument` with field violations |
| `SetRepoMirror` | `repo:admin` on the repository. Sets an override, even if global mirroring is disabled; empty cron and absent all-branches inherit the global values |
| `RemoveRepoMirror` | `repo:admin` on the repository. Removes the override |
| `SetRepoMirrorExcluded` | `repo:admin` on the repository. Opts out of or into the global template; a URL override wins over exclusion |
| `GetMirrorStatus` | Read access to the repository. Error `detail` is returned only with `repo:admin` |
| `ListMirrorStatus` | Owner rights |
| `SyncMirror` | `repo:admin` for `repo`, or owner rights for `all=true` (with empty `repo`). Returns per-repository results, including queued and no-op indicators and a per-repository `error`; `all=true` continues past failing repositories and skips disabled ones |

Cron expressions have five fields, run in UTC and must be at least five minutes
apart. Mirrors push the default branch (or every branch with `all_branches`) and
tags. `force` lifts a pause, skips the no-op check and the 60-second manual sync
throttle; it **never** performs a Git force push. Pushes are atomic: one rejected
ref fails the whole push. After key rotation, add the new public key to remotes
and sync with `force` to recover from authentication failures. Configuration can
be saved without `ERMITE_SECRETS_KEY`, but pushes cannot run without it.

`EventService.Watch` adds `mirror_failed` (field 23, `MirrorFailed`) when a mirror
starts failing (ok or disabled to failing or paused, once per incident), and `mirror_recovered`
(field 24, `MirrorRecovered`) when a failing or paused mirror succeeds again.
These are transition events, not events for every attempt. They are delivered on
`repo:<name>` and `home`, subject to repository visibility. Neither event carries
a URL, reason or error detail (`MirrorFailed` field 4, `reason`, was removed).

## ReleaseService

Servers advertise `releases` in `GetVersionResponse.features`.

| RPC | Behavior |
|---|---|
| `CreateRelease`, `GetRelease`, `ListReleases`, `UpdateRelease`, `DeleteRelease` | Manage releases; get selects by id, tag or latest. Lists are paginated, newest first. Updates use a field mask |
| `UploadReleaseAsset` | Client stream: metadata and nonnegative exact size first, then data in chunks of at most 1 MiB. `replace` replaces a taken name |
| `UpdateReleaseAsset`, `DeleteReleaseAsset`, `ListReleaseAssets` | Rename/relabel with a field mask, delete, or list uploaded assets by name |
| `DownloadReleaseAsset` | Select by asset id, tag/name or latest/name; metadata first, then chunks of at most 1 MiB. Resume with a byte offset |
| `GetReleaseUsage` | Repository usage including reserved uploads, quota, asset size and count limits |
| `ListUnreleased` | Non-archived repositories whose default branch has commits after its nearest tag (count capped at 500, `commits_capped`). Access as `JournalService`; feature `journal` |

Published releases follow repository read access; drafts are visible only to
writers. Writes require `release:write` (`SCOPE_RELEASE_WRITE = 13`) or a job
token with `contents: write` for that repository. `release:draft`
(`SCOPE_RELEASE_DRAFT = 15`, feature `token.release_draft`) only creates
drafts, edits drafts that stay drafts and manages their assets; other writes
return `permission_denied`. Branch-limited tokens cannot write releases. Unreadable objects return `not_found`. Duplicate tags or asset
names return `already_exists`; limits return `resource_exhausted`. Publishing
requires an existing tag or `target_commitish` to create it; existing tags never
move. `make_latest` is a boolean pin, and updates use mask presence.

`EventService.Watch` adds `release_published` (27), `release_updated` (28),
`release_deleted` (29) and `release_unpublished` (30), delivered on `repo:<name>`
and `home` subject to repository visibility. Payloads carry repository, release
id and tag; all except deletion also carry draft and prerelease flags. Tag
deletion turns a release into a draft without deleting its assets.

Text edits publish `issue_edited` (event 32) and `merge_request_edited` (event 33), carrying the updated item and `changed_fields`. Clients ignore unknown event kinds. Issue history retains at most 500 entries; edits after the cap still persist and publish live events.

## JournalService

Owner rights or a token with `journal:read` (`SCOPE_JOURNAL_READ = 14`).
A token limited to repositories sees only theirs. Requires feature `journal`.

| RPC | Purpose |
|---|---|
| `ListActivity` | Journal entries at or after `since` (required, not in the future), newest first, optionally for one repository and some kinds. Paginated: `page_size` 100 by default, 500 at most |

Entries cover merge requests and issues opened, merged or closed, tags created
or deleted, releases published and pushes to default branches. They are kept
30 days; an older `since` returns what is kept. Issue entries of repositories
with issues off and entries of deleted repositories are left out.

## DepsService

All methods are owner-only. Requires feature `deps`.

| RPC | Purpose |
|---|---|
| `ListDependencyUpdates` | Pending updates, optionally for one repository |
| `CheckDependencies` | Check one non-archived repository synchronously |
| `OpenDependencyUpdates` | Open or update the Bernard MR; refuses stale expected versions |
| `IgnoreDependencyUpdates` | Ignore the exact expected versions; refuses stale versions |
| `SnoozeDependencyUpdates` | Hide the card for seven days |
| `SetDependencyAutoOpen` | Set `enabled` for `repo`; returns its updates (feature `deps.auto`) |
| `SetDependencyGenerate` | Set or clear the post-update generator for `repo`; read back with `ListDependencyUpdates` (feature `deps.generate`) |
| `SplitDependency` | Split `ecosystem`/`name` from its major family in `repo`; `split = false` joins it back; returns its updates (feature `deps.families`) |

`RepoDependencyUpdates.batches` contains independently opened/ignored batches:
`key` (empty for base), `updates`, `state`, `error`, `run_id`,
`merge_request_number`, and `outdated` (the MR no longer matches the updates).
Open and Ignore select `batch` (empty means base); `expected_versions` is the
complete set for that batch. Snooze remains repository-wide. The deprecated
repository fields `updates`, `merge_request_number`, `state`, `error`, and
`run_id` mirror the base batch for older clients. `DependencyUpdate.new_name`
is the new module path for a Go import-path major, empty otherwise.

With feature `deps.auto`, patch/minor batches automatically open draft MRs;
`RepoDependencyUpdates.auto_open` controls this per repository. Batches carry
`branch`, `title`, and `adopted`: a human push adopts the branch, which Bernard
no longer rewrites. `repro` lists local commands to reproduce a failure.
With `deps.families`, majors group by npm scope or Go/Actions owner;
`split_out` lists `DependencyName` pairs (`ecosystem`, `name`) split out of families.
With `deps.queue`, `ListDependencyUpdatesResponse.queue` reports server-wide
`running`, concurrency `limit`, and `queued` counts for the persistent run queue.
Batch `queue_position` is zero when not queued and one for next. `STATE_QUEUED`
waits for the server step; `STATE_DRAFTED` means the draft MR was pushed and
is waiting for a deps-run slot.

New versions publish `dependency_updates_found` on the owner topic only.

Runners opt into dependency jobs with `FetchJobRequest.kinds = ["workflow", "deps"]`;
an empty list means workflow jobs only. Runners additionally advertise
`deps.npm` for npm updates and `deps.gomod-path-majors` for Go import-path
majors in that same list; these capabilities accompany `deps`.
Jobs with `DepsJob.generate` require a poll advertising `deps`, `deps.generate`,
and all other capabilities the update needs. Eligibility precedes priority.
Without an eligible poll the job waits under the normal queue timeout.
Generated files count toward the same report limits as update files.
`DepsJob` supports `gomod` and `npm`, with `go_version` and `node_version`.
Each `DepsJobUpdate` carries `ecosystem`, `directory`, `name`, `version`,
`new_name` (new Go module path), `range` (npm specifier with operator),
`manager` (`npm`, `pnpm`, `yarn`, `bun`), `manager_version` (empty for default),
and `root` (repository-relative install root, empty for repository root).
`DepsFile` carries Go manifests or import-path-major source changes, npm
manifests or lockfiles, or regular files created or replaced by the generator.
The server validates every path against the update rules and generator config
snapshotted at dispatch. Protected paths are refused even if a glob matches;
`go.mod` and `go.sum` are allowed only by the update rules. One out-of-policy
file rejects the entire report. A dependency job has `Job.deps` set.
With feature `deps.runs` it is a job of a run (`run_id`, `job_token`, `WatchJob`
cancel) and the job calls take the job token; older servers send an empty
`job_token`, run 0 and an ID prefixed `deps-`, and the runner token
authenticates the job calls. Complete the job with
`CompleteJobRequest.deps_report`: no more than 64 files, 2 MiB per file, 8 MiB
of content total. `DependencyBatch.run_id` names the run; deprecated `RepoDependencyUpdates.run_id`
names the base batch run.
