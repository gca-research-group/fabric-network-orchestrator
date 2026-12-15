# Policy configuration implementation report

Implemented the revised policy-only specification. Custom MSP IDs are not introduced.

## Model, configuration, and resolution

The shared model adds `PolicyType` (`Signature`, `ImplicitMeta`), `Policy`, named `Policies` maps, `OrganizationPolicies`, and `ProfilePolicies`. Existing entities gain only optional policy properties. YAML, JSON, and TOML deserialize equivalent effective policy maps. Existing YAML/TOML duplicate detection is retained; JSON policy objects receive a duplicate-key pass before decoding.

All policy default assignment now belongs to `internal/config/default-values.go`. Independent maps are built by the shared `policy.Merge` operation; overrides replace complete definitions. Validation and generation consume the same materialized maps. Missing types/rules never inherit attributes from defaults. Programmatic callers use `config.ApplyDefaults`; loaders already prepare and validate configurations. `config.ValidateConfig` prepares private policy copies for its read-only API.

## Validation and artifacts

Validation stays in `internal/validate/`, is wired into `validate.Config`, and accumulates independent errors. It checks Fabric configuration names, required/supported types and rules, organisation leaf restrictions, ordering membership compatibility, native signature syntax/roles/thresholds, undefined and out-of-scope MSPs, and effective immediate-child ImplicitMeta references. Partial child presence is valid; no warning subsystem was added.

The native parser is pinned to Fabric v3.1.4 commit `57f91e9b60bcca109834dc2deb60157444863bae` (Go pseudo-version `v1.4.0-rc1.0.20260223074757-57f91e9b60bc`). The pseudo-version reflects Fabric's module tagging, not the parser's release. The parser, validator, and integration tests use `fabric-protos-go-apiv2` v0.3.7 and the maintained `google.golang.org/protobuf/proto` API directly; no `protoadapt` conversion is needed. Comparing the 2.5.15 and 3.1.4 parser source showed only protobuf import changes and comments, preserving grammar and threshold behavior. The project's Go version stays unchanged. Dependencies are normalized with `go mod tidy`.

Artifact builders serialize complete, sorted policy maps with `Type` and `Rule`. Profiles override the whole policy map explicitly rather than relying on recursive YAML merging. Existing non-policy anchors, topology, MSP directories, certificates, capabilities, and consensus construction remain. Generated YAML formatting changes; effective legacy policy behavior is compared to the retained original artifact.

## Compatibility decisions and deployment

- Both MSP naming conventions remain unchanged. All callers use the shared `internal/membership` package directly; configuration-package resolver wrappers were removed. This keeps both naming functions in one place without a configuration/validation import cycle.
- Application membership remains exactly as generated today: every organisation has an application definition, even without peers; profile references select those definitions. Consequently, peerless organisations can declare application policies. Ordering membership still requires orderers. The revised specification explicitly makes role compatibility conditional on existing generation behavior.
- The removed `MAJORITYKey` constant contained `ANY`. Actual defaults therefore remain `ANY`, including application endorsement/lifecycle and admin policies. Explicit `MAJORITY` works; this feature does not silently change legacy governance.
- Organisation roles and profiles receive independent maps. Custom names do not imply ACL/resource/modification-policy associations.
- Chaincode signature/channel-policy flags remain unchanged, and neither flag is added when Fabric should select its application endorsement default. Approval/commit target existing participating peer organisations; installation/package behavior is unchanged. Readiness failures return contextual errors rather than panic or disappear. Fabric remains responsible for policy evaluation.

## Helper naming and boundary cleanup

Configuration owns peer port defaults (7051), existing orderer defaults (7050), and capability-based version defaults. Deployment code now consumes those fields directly. Existing two-part peer image tag formatting is retained as a rendering operation. Unused version/CA helpers and redundant port/network fallback wrappers were removed. Missing network names and chaincode versions remain validation errors; their unreachable deployment defaults were removed rather than making those fields optional. Programmatic callers must prepare and validate their configuration before invoking deployment packages.

The configtx builder uses `membership.OrdererOrganizations` and relies on configuration's resolved anchor selection and port. Its private `policiesNode` helper owns YAML serialization. Collection helpers are now `ChaincodesByName` and `ProfilesByName`; lifecycle helpers are `QueryPackageID`, `NextApprovalSequence`, and `channelPeerOrganizations`. Unused policy constants were removed from configtx while the effective legacy ANY defaults remain unchanged.

## Verification

- `go test ./...`: passed after adding empty policy maps to the complete experiment seed.
- Focused configuration, validation, artifact, chaincode, and workflow tests: passed.
- `go test -tags integration ./integration -run TestPolicyRuntime -count=1`: compiled and completed with runtime opt-in unset; live tests were skipped.
- `git diff --check`: passed.
- Initial Docker Linux daemon probe was unavailable. During the sequence regression investigation, Docker was reachable outside the sandbox and a read-only readiness query on the existing network succeeded. Full network deployment and actual endorsement enforcement have not been executed here.

The opt-in integration test covers legacy defaults, each organisation role, profile policies, separate profiles/channels, and chaincode endorsement. It compares policies from actual fetched configuration blocks and tests successful two-peer endorsement, rejected single-peer endorsement, and ledger state. These scenarios are implemented but not runtime-verified in this environment.

## First-deployment sequence regression

A fresh peer has no approved chaincode definition, so the existing query helper returns zero. Readiness previously forwarded that zero to Fabric, whose CLI rejects it before checking the channel. The readiness check now uses sequence 1 when no prior approval exists, while preserving nonzero approval sequences and the existing sequence-mismatch retry. This is runtime lifecycle state handling, not a configuration default. Making readiness failures explicit exposed this pre-existing zero-sequence path.

`go test ./internal/chaincode -run TestFirstDeploymentUsesSequenceOne -count=1` reproduced the exact reported error before the fix and passed afterward. Executor regression tests cover fresh one- and two-organisation approval/commit, existing sequences, retry behavior, and policy flag preservation. The full repository test suite also passes. A read-only live query against `tools.org1.network-with-chaincode.com` for Asset 1.0 on defaultchannel with sequence 1 succeeded and returned false approvals for Org1MSP, Org2MSP, and Org3MSP. No approvals or commits were submitted during this verification.

## Approved-sequence query errors

`QueryCurrentApprovedSequence` now returns `(int, error)`. Zero with no error means Fabric explicitly reported that the requested approved definition is absent. Only the complete diagnostic matching the chaincode/channel is accepted, including the known backing-implementation wrapper; connection, permission, container, storage, and JSON failures are propagated with context. Invalid or missing sequence fields in successful responses are errors.

`NextApprovalSequence` and `IsChaincodeCommitted` now return errors, and lifecycle callers propagate them. Readiness still starts at sequence one when no definition exists. Commit reports a missing approval before issuing a sequence-zero command. Tests reproduce a swallowed query error before the fix and cover all caller paths, native missing-definition messages, malformed responses, and initial sequence handling. A read-only query on the existing Fabric network confirmed the actual missing-definition diagnostic.

## Limits and unresolved runtime verification

Validation checks structural/syntactic/referential consistency, not satisfiability. Some thresholds accepted by native Fabric are unsatisfiable and are intentionally retained. The automated workflow cannot acquire arbitrary identities or satisfy arbitrary signature policies; it reports Fabric failures without weakening rules. No warning channel, policy satisfaction engine, ACLs, custom modification policies, or topology redesign was added. Actual Fabric 2.x/3.x deployment compatibility and runtime enforcement require executing the documented integration suite on an available runtime.

## Changed files

| File | Change |
| --- | --- |
| `README.md` | Links the policy reference and complete example. |
| `go.mod` | Pins Fabric 3.1.4 native parser and APIv2 protobuf dependencies without changing Go version. |
| `go.sum` | Records dependency checksums. |
| `internal/spec/spec.go` | Adds optional policy collections to organisations and profiles. |
| `internal/membership/organizations.go` | Owns shared application and ordering membership selection, preserving existing participation and ordering. |
| `internal/membership/msp.go` | Owns shared role-specific MSP identity resolution, imported by configuration and validation. |
| `internal/policy/merge.go` | Owns independent whole-policy merging; default assignments remain in configuration. |
| `internal/spec/policy.go` | Defines policy types and named policy collection types. |
| `internal/config/config.go` | Exports aliases for the new domain types and constants. |
| `internal/config/default-values.go` | Owns policy and node defaults, including the relocated peer port default, merges overrides, and exposes ApplyDefaults for programmatic callers. |
| `internal/config/helper.go` | Removes MSP resolver wrappers and names collection helpers ChaincodesByName and ProfilesByName. |
| `internal/config/loader.go` | Checks JSON policy duplicates before normal decoding; existing defaulting/validation order remains. |
| `internal/config/json-duplicates.go` | Detects duplicate JSON keys in policy configuration through named value/object/array readers before they can be overwritten. |
| `internal/config/validate.go` | Resolves effective policy maps on private slices before read-only validation. |
| `internal/config/policy_test.go` | Tests all encodings, independent default merging, incomplete definitions, and duplicate keys. |
| `internal/validate/rules.go` | Adds stable policy and membership rule IDs. |
| `internal/validate/validate.go` | Wires policy validation into pre-deployment validation. |
| `internal/validate/policy.go` | Builds named policy scopes, orchestrates organisation/profile validation, and checks policy structure/types. |
| `internal/validate/policy-signature.go` | Parses native signature policies and checks network/scope MSP references. |
| `internal/validate/policy-implicit-meta.go` | Checks ImplicitMeta syntax and immediate-child policy references. |
| `internal/validate/policy_test.go` | Covers native thresholds, nesting, roles, scopes, names, hierarchy, partial child presence, and accumulated violations. |
| `internal/configtx/application.go` | Removes deployment-owned application policy defaults. |
| `internal/configtx/channel.go` | Removes deployment-owned channel policy defaults. |
| `internal/configtx/orderer.go` | Removes deployment-owned ordering policy defaults; retains capabilities and topology. |
| `internal/configtx/organization.go` | Renders supplied effective role-specific policy maps. |
| `internal/configtx/policy.go` | Serializes complete maps through private policiesNode with sorted names and unchanged rule strings using Fabric Type/Rule keys. |
| `internal/compose/peer.go` | Resolves peer MSP IDs directly through membership. |
| `internal/compose/orderer.go` | Resolves orderer MSP IDs directly through membership. |
| `internal/compose/tools.go` | Resolves administrative CLI MSP IDs directly through membership. |
| `internal/configtx/builder.go` | Consumes resolved organisation policies, preserves stable organisation ordering, and shares both application and orderer membership selection, and consumes resolved anchors/ports. |
| `internal/configtx/profile.go` | Writes separate complete policy maps for channel, application, and ordering groups in each profile. |
| `internal/configtx/policy_test.go` | Checks all generated scopes, isolation, custom names, BlockValidation, IDs, and legacy effective policy equivalence. |
| `internal/chaincode/approve.go` | Targets participating peer organisations and propagates contextual readiness/approval errors. |
| `internal/chaincode/commit.go` | Selects a participating submitter and endorsement targets; reports contextual commit failures. |
| `internal/chaincode/helper.go` | Shares channel membership selection and returns readiness/decode failures instead of swallowing errors or panicking. |
| `internal/chaincode/policy_test.go` | Checks unchanged explicit/default flags, channel targets, and policy failure diagnostics. |
| `internal/application/workflows_test.go` | Prepares programmatic fixture through the configuration defaulting boundary. |
| `internal/application/testdata/artifacts/configtx.yml` | Updates the golden serialization to explicit effective profile maps. |
| `internal/application/testdata/artifacts/configtx-legacy.yml` | Retains the original artifact for semantic backward-compatibility comparison. |
| `internal/experiment/seed/seed.yaml` | Represents new fields with empty maps while preserving seed behavior. |
| `integration/policies_test.go` | Adds explicit opt-in live deployment/config-block/endorsement tests for six scenarios. |
| `samples/network-with-policies.yml` | Provides organisation/profile policies and a chaincode explicitly selecting the custom JointApproval policy alongside the other top-level sample configurations. |
| `docs/policies.md` | Documents DSL, defaults, MSP scopes, validation, lifecycle limits, and integration execution. |
| `docs/policy-implementation-report.md` | Records implementation decisions, validation evidence, limitations, and this file inventory. |
| `internal/config/default-values_test.go` | Checks loading of omitted ports/versions, preservation of explicit settings, and continued rejection of missing chaincode versions. |
| `internal/configtx/constants.go` | Removes unused policy constants, including the misleading MAJORITYKey alias. |
| `internal/compose/helpers.go` | Removes deployment-time default fallbacks; preserves explicit peer image tag formatting and updates collection helper calls. |
| `internal/compose/image_test.go` | Tests unchanged two-part peer and orderer image tags. |
| `internal/compose/render.go` | Consumes configured network names and peer ports directly. |
| `internal/application/workflows.go` | Uses the validated network name directly when stopping containers. |
| `internal/network/helper.go` | Uses configured peer ports directly for TLS endpoints. |
| `internal/network/channel.go` | Uses ProfilesByName and configured peer ports for channel operations. |
| `internal/network/genesis-block.go` | Uses ProfilesByName for profile lookup. |

| `internal/config/json-duplicates_test.go` | Tests duplicate names/fields, escaped keys, sibling paths, scope isolation, unrelated keys, and malformed/trailing JSON. |

| `internal/chaincode/approved-sequence.go` | Distinguishes confirmed missing definitions from command/decode failures and returns contextual errors. |
| `internal/chaincode/approved-sequence_test.go` | Covers confirmed absence, failed/malformed queries, error propagation, and initial sequence handling. |
