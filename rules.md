# Configuration Validation Reference

This document describes the **54 validation rules** reached by `Config` in `internal/validate/validate.go`, including the rules called through `ValidateTopologyFn` and `ValidatePolicies`. Rule IDs are defined in `internal/validate/rules.go`.

Validation collects errors and returns them with `errors.Join`; it does not stop at the first failed rule. An empty configuration collection is checked only where a rule below explicitly requires an element.

## Notation and shared behavior

- `C` is the configuration; `o` is an organization; `p` is a peer; `ord` is an orderer; `pr` is a profile; `ch` is a channel; `cc` is a chaincode in `ch.Chaincodes`.
- `Organizations(pr)` is the list of organization names referenced by a profile.
- Required strings reject empty and whitespace-only values. Values are not rewritten or trimmed before other checks; optional empty values keep their documented defaulting behavior.
- Duplicate checks use exact, case-sensitive string equality. Empty and whitespace-only values are skipped by duplicate checks, including organization names.
- `OptionalPort(n)` means `n = 0 ∨ 1 ≤ n ≤ 65535`. Zero represents an unset port.
- `Capabilities = {"V2_0", "V2_5", "V3_0"}`. Their minimum binary versions are `2.0.0`, `2.5.0`, and `3.0.0`, respectively.
- Defaults belong to `internal/config/default-values.go` and are applied before validation when loading configuration. `config.ValidateConfig` applies policy and consensus defaults to a private copy. Direct `validate.Config` calls must supply resolved BFT options; validation does not assign defaults.

## Network and output (3 rules)

### Invalid Output Directory Name (`output.directory-name.invalid`)

The output path must be nonempty and contain at least one valid directory component. After removing the platform-recognized volume prefix, both `/` and `\` separate components. Empty components and `.` are ignored; `..` is rejected. Every remaining component must match `^[a-zA-Z0-9._-]+$`.

Empty output is rejected by this rule; there is no separate `output.required` rule.

### Invalid Network Name (`network.name.invalid`)

A network name must be nonblank, start with a letter or number and contain only letters, numbers, underscores, dots, or dashes.

**Formal:** `Match("^[a-zA-Z0-9][a-zA-Z0-9_.-]*$", C.Network)`.

### No Organizations (`organizations.required`)

At least one organization must be configured.

**Formal:** `|C.Organizations| ≥ 1`.

## Organizations and certificate authorities (7 rules)

### Empty Organization Name (`organization.name.required`)

**Formal:** `∀ o ∈ C.Organizations, TrimSpace(o.Name) ≠ ""`.

### Invalid Domain (`domain.invalid`)

Each organization domain must be nonblank and contain at least two dot-separated labels. Each label contains 1–63 ASCII letters, digits, or hyphens, starting and ending with a letter or digit. Matching is case-insensitive; there is no separate total-domain-length check.

**Formal:** Every domain must match `^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+)$`.

### Invalid Organization Users (`organization.users.invalid`)

The user count cannot be negative; zero is accepted.

**Formal:** `∀ o ∈ C.Organizations, o.Users ≥ 0`.

### Invalid Certificate Authority Port (`certificate-authority.port.invalid`)

**Formal:** `∀ o ∈ C.Organizations, OptionalPort(o.CertificateAuthority.ExposePort)`.

### Duplicate Organization Name (`organization.name.duplicate`)

Nonblank organization names must be unique across the configuration. Blank names are handled by the required-name rule.

**Formal:** For distinct organization entries `o₁` and `o₂` with nonblank names, `o₁.Name ≠ o₂.Name`.

### Duplicate Organization Domain (`organization.domain.duplicate`)

Nonblank organization domains must be unique across the configuration. Comparison is case-sensitive even though domain syntax matching is case-insensitive.

**Formal:** For distinct organizations with nonblank domains, `o₁.Domain ≠ o₂.Domain`.

### Multiple Bootstrap Organizations (`organization.bootstrap.multiple`)

At most one organization may have `Bootstrap = true`. This check accepts zero bootstrap organizations. Configuration defaulting normally selects an organization with orderers if none is marked.

**Formal:** `|{o ∈ C.Organizations : o.Bootstrap}| ≤ 1`.

## Peers (7 rules)

### Empty Peer Name (`peer.name.required`)

**Formal:** Every configured peer has `TrimSpace(p.Name) ≠ ""`.

### Empty Peer Subdomain (`peer.subdomain.required`)

Only presence is checked; this rule does not validate hostname syntax.

**Formal:** Every configured peer has `TrimSpace(p.Subdomain) ≠ ""`.

### Invalid Peer Port (`peer.port.invalid`)

**Formal:** Every configured peer satisfies `OptionalPort(p.ExposePort)`.

### Invalid Peer Internal Port (`peer.internal-port.invalid`)

**Formal:** Every configured peer satisfies `OptionalPort(p.Port)`.

### Duplicate Peer Name (`peer.name.duplicate`)

Nonblank peer names must be unique within their organization. Reusing a name in another organization is accepted.

**Formal:** For distinct peers in the same organization with nonblank names, `p₁.Name ≠ p₂.Name`.

### Duplicate Peer Subdomain (`peer.subdomain.duplicate`)

Nonblank peer subdomains must be unique within their organization. This check does not compare peers with orderers.

**Formal:** For distinct peers in the same organization with nonblank subdomains, `p₁.Subdomain ≠ p₂.Subdomain`.

### Invalid Peer Version (`peer.version.invalid`)

A specified peer version must meet the stricter minimum required by the channel and application capabilities. Empty versions are accepted by validation.

**Formal:** `p.Version = "" ∨ ParsedVersion(p.Version) ≥ max(MinBinaryVersion[C.Capabilities.Channel], MinBinaryVersion[C.Capabilities.Application])`.

The version must contain one to three numeric components. See the binary-version comparison behavior below.

## Orderers (6 rules)

### Empty Orderer Name (`orderer.name.required`)

**Formal:** Every configured orderer has `TrimSpace(ord.Name) ≠ ""`.

### Empty Orderer Subdomain (`orderer.subdomain.required`)

Only presence is checked; this rule does not validate hostname syntax or subdomain uniqueness.

**Formal:** Every configured orderer has `TrimSpace(ord.Subdomain) ≠ ""`.

### Invalid Orderer Port (`orderer.port.invalid`)

**Formal:** Every configured orderer satisfies `OptionalPort(ord.ExposePort)`.

### Invalid Orderer Internal Port (`orderer.internal-port.invalid`)

**Formal:** Every configured orderer satisfies `OptionalPort(ord.Port)`.

### Duplicate Orderer Name (`orderer.name.duplicate`)

Nonblank orderer names must be unique within their organization. Reusing a name in another organization is accepted.

**Formal:** For distinct orderers in the same organization with nonblank names, `ord₁.Name ≠ ord₂.Name`.

### Duplicate Orderer Subdomain (`orderer.subdomain.duplicate`)

Nonblank orderer subdomains must be unique within their organization. Reusing a subdomain in another organization is accepted.

**Formal:** For distinct orderers in the same organization with nonblank subdomains, `ord₁.Subdomain ≠ ord₂.Subdomain`.

### Invalid Orderer Version (`orderer.version.invalid`)

A specified orderer version must meet the stricter minimum required by the channel and orderer capabilities. Empty versions are accepted by validation.

**Formal:** `ord.Version = "" ∨ ParsedVersion(ord.Version) ≥ max(MinBinaryVersion[C.Capabilities.Channel], MinBinaryVersion[C.Capabilities.Orderer])`.

The version must contain one to three numeric components. See the binary-version comparison behavior below.

## Profiles (8 rules)

### Profile Requires Orderers (`profile.orderers.required`)

Each profile must include at least one organization with an orderer.

**Formal:** `∀ pr ∈ C.Profiles, Σ |o.Orderers| ≥ 1`, summed over configured organizations whose names appear in `pr.Organizations`.

If no profiles are configured, the configuration must still contain at least one orderer.

### Empty Profile Name (`profile.name.required`)

**Formal:** `∀ pr ∈ C.Profiles, TrimSpace(pr.Name) ≠ ""`.

### Duplicate Profile Name (`profile.name.duplicate`)

Nonblank profile names must be unique across the configuration.

**Formal:** For distinct profiles with nonblank names, `pr₁.Name ≠ pr₂.Name`.

### Empty Profile Organizations (`profile.organizations.required`)

Each profile must contain at least one organization reference.

**Formal:** `∀ pr ∈ C.Profiles, |Organizations(pr)| ≥ 1`.

### Invalid Consensus Type (`profile.consensus-type.invalid`)

The consensus type must be empty or exactly one of the supported values. This rule does not check consensus compatibility with versions or capabilities.

**Formal:** `∀ pr ∈ C.Profiles, pr.Consensus.Type ∈ {"", "etcdraft", "BFT"}`.

### Profile References Undefined Organization (`profile.organization.undefined`)

Each referenced organization name must exist in the configuration. The helper reports the first undefined reference per profile. Duplicate references are accepted.

**Formal:** `∀ pr ∈ C.Profiles, ∀ name ∈ Organizations(pr), ∃ o ∈ C.Organizations : o.Name = name`.

### Invalid BFT Fault Tolerance (`profile.bft.fault-tolerance.invalid`)

For a BFT profile, `consensus.bft.faultTolerance` must be defined and nonnegative after defaulting. An omitted block or field defaults to `1`; explicit `0` is preserved. An omitted consensus type defaults to `etcdraft`. Raft discards BFT options during normalization and omits them when serialized.

**Formal:** For each BFT profile, `f = pr.Consensus.BFT.FaultTolerance` is defined and `f ≥ 0`.

### Insufficient BFT Orderers (`profile.bft.orderers.insufficient`)

For each BFT profile with a resolved, nonnegative tolerance, the global ordering topology must contain enough nodes to meet that tolerance. Count orderers across all configured organizations, independently of profile application membership. Extra orderers are accepted. Missing or negative tolerance is reported by its own rule.

**Formal:** `n = Σ |o.Orderers| ≥ 3f + 1`.

Thus `f = 0` requires one orderer, `f = 1` requires four, and `f = 2` requires seven. This checks node cardinality, not independent failure domains or consensus/capability compatibility. Existing BFT configurations without a tolerance now require at least four orderers.

## Channels (4 rules)

### Empty Channel Profile (`channel.profile.required`)

**Formal:** `∀ ch ∈ C.Channels, TrimSpace(ch.Profile) ≠ ""`.

### Invalid Channel Name (`channel.name.invalid`)

Channel names must contain 1–249 characters, start with a lowercase ASCII letter, and otherwise contain only lowercase ASCII letters, digits, dots, or dashes. Empty and whitespace-only names also fail this rule; there is no separate required-name rule.

**Formal:** `∀ ch ∈ C.Channels, Match("^[a-z][a-z0-9.-]{0,248}$", ch.Name)`.

### Duplicate Channel Name (`channel.name.duplicate`)

Nonblank channel names must be unique across the configuration.

**Formal:** For distinct channels with nonblank names, `ch₁.Name ≠ ch₂.Name`.

### Undefined Channel Profile (`channel.profile.undefined`)

Each nonblank channel profile reference must match a defined nonempty profile name. Blank references are handled by the required-profile rule.

**Formal:** `TrimSpace(ch.Profile) = "" ∨ ∃ pr ∈ C.Profiles : pr.Name = ch.Profile`.

## Chaincodes (5 rules)

These rules apply to each entry in each channel's `Chaincodes` list.

### Empty Chaincode Name (`chaincode.name.required`)

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, TrimSpace(cc.Name) ≠ ""`.

### Empty Chaincode Path (`chaincode.path.required`)

The source path must be nonblank. This rule does not check existence or source contents.

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, TrimSpace(cc.Path) ≠ ""`.

### Invalid Chaincode Path (`chaincode.path.invalid`)

Every nonblank source path must resolve to an accessible directory. Missing paths, filesystem access errors, and files are rejected. Relative paths resolve against the current working directory, matching deployment volume handling. Empty paths are handled only by `chaincode.path.required`.

**Formal:** `TrimSpace(cc.Path) ≠ "" ⇒ Stat(cc.Path) succeeds ∧ Stat(cc.Path).IsDir()`.

### Empty Chaincode Version (`chaincode.version.required`)

The version must be nonblank. No version-format check is applied.

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, TrimSpace(cc.Version) ≠ ""`.

### Unsupported Chaincode Language (`chaincode.language.unsupported`)

The language name must be empty or exactly one of the supported values. Configuration defaulting assigns `golang` when empty.

**Formal:** `cc.Language.Name ∈ {"", "golang", "java", "node"}`.

### Duplicate Chaincode Name (`chaincode.name.duplicate`)

Nonblank chaincode names must be unique within a channel. Reusing a name in another channel is accepted.

**Formal:** For distinct chaincodes in the same channel with nonblank names, `cc₁.Name ≠ cc₂.Name`.

## Capabilities (3 rules)

### Unsupported Channel Capability (`capability.channel.unsupported`)

**Formal:** `C.Capabilities.Channel ∈ Capabilities`.

### Unsupported Application Capability (`capability.application.unsupported`)

**Formal:** `C.Capabilities.Application ∈ Capabilities`.

### Unsupported Orderer Capability (`capability.orderer.unsupported`)

**Formal:** `C.Capabilities.Orderer ∈ Capabilities`.

## Exposed ports (1 rule)

### Exposed Port Conflict (`exposed-port.conflict`)

Positive exposed ports must be unique across all configured certificate authorities, peers, and orderers. Zero and negative ports are skipped by conflict detection; negative values are rejected by the service-specific port rules. Positive values above 65535 still participate in conflict detection and also fail range validation.

**Formal:** For distinct service entries `s₁` and `s₂` with positive exposed ports, `s₁.ExposePort ≠ s₂.ExposePort`.

## Policies (8 rules)

These checks run on effective policies after defaults and overrides. See the
[policy configuration reference](docs/policies.md) for policy scopes and examples.

### Invalid Policy Name (`policy.name.invalid`)

Names must be nonempty, at most 249 characters, contain only ASCII letters,
digits, dots, or hyphens, and differ from `.` and `..`.

### Invalid Policy Type (`policy.type.invalid`)

Every policy must specify exactly `Signature` or `ImplicitMeta`. Missing, empty,
whitespace-only, and unknown types use this rule.

### Unsupported Policy Type (`policy.type.unsupported`)

Organization policies accept only `Signature`; profile policies also accept
`ImplicitMeta`.

### Invalid Policy Rule (`policy.rule.invalid`)

Rules must be nonblank and parse successfully for their policy type. Signature
rules use the Fabric policy parser. ImplicitMeta rules use exactly
`<ANY|ALL|MAJORITY> <SubPolicyName>` with one space and a valid subordinate name.
Blank rules are rejected without parsing; rules with invalid or unsupported
types are not parsed.

### Undefined Policy MSP (`policy.msp-id.undefined`)

Signature policy principals must reference MSP identifiers defined in the network.

### Out-of-Scope Policy MSP (`policy.msp-id.out-of-scope`)

Defined MSP identifiers must also belong to the policy's allowed scope.

### Undefined Subordinate Policy (`policy.sub-policy.undefined`)

An ImplicitMeta subordinate policy must exist in at least one immediate child
group. Partial child presence is accepted; a grandchild alone does not qualify.

### Ordering Policies Without Membership (`organization.orderer-policies.invalid`)

An organization with nonempty ordering policies must contain orderers. When this
membership is absent, ordering-policy contents are not checked, avoiding
misleading subordinate errors; independent application policies are still checked.

## Binary-version comparison behavior

`validateBinary` accepts an empty version because configuration loading supplies
version defaults. Otherwise, a version must have one to three dot-separated,
nonempty ASCII digit components, each representable as a Go `int`. Missing minor
or patch components are zero: `3`, `3.0`, and `3.0.0` compare equally. Signs,
spaces, prefixes, suffixes, empty components, extra components, and overflowing
integers are rejected. This numeric image-tag format does not accept prerelease
or build suffixes.

The parsed triples are compared lexicographically against the stricter capability
minimum. A malformed version is rejected by `peer.version.invalid` or
`orderer.version.invalid`. Unsupported capabilities are rejected by their own
rules; when no supported minimum exists, only version syntax is checked.
