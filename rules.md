# Configuration Validation Reference

This document describes the **47 validation rules** reached by `Config` in `internal/validate/validate.go`, including the rules called through `ValidateTopologyFn`. Rule IDs are defined in `internal/validate/rules.go`.

Validation collects errors and returns them with `errors.Join`; it does not stop at the first failed rule. An empty configuration collection is checked only where a rule below explicitly requires an element.

## Notation and shared behavior

- `C` is the configuration; `o` is an organization; `p` is a peer; `ord` is an orderer; `pr` is a profile; `ch` is a channel; `cc` is a chaincode in `ch.Chaincodes`.
- `Organizations(pr)` is the list of organization names referenced by a profile.
- Required strings are compared with `""`; whitespace is not trimmed.
- Duplicate checks use exact, case-sensitive string equality. Empty values are skipped by duplicate checks except for organization names, whose topology check also detects repeated empty names.
- `OptionalPort(n)` means `n = 0 ∨ 1 ≤ n ≤ 65535`. Zero represents an unset port.
- `Capabilities = {"V2_0", "V2_5", "V3_0"}`. Their minimum binary versions are `2.0.0`, `2.5.0`, and `3.0.0`, respectively.
- Defaults belong to `internal/config/default-values.go` and are applied before validation when loading configuration. `config.ValidateConfig` applies consensus defaults to a private copy. Direct `validate.Config` calls must supply resolved BFT options; validation does not assign defaults.

## Network and output (4 rules)

### Invalid Output Directory Name (`output.directory-name.invalid`)

The output path must be nonempty and contain at least one valid directory component. After removing the platform-recognized volume prefix, both `/` and `\` separate components. Empty components and `.` are ignored; `..` is rejected. Every remaining component must match `^[a-zA-Z0-9._-]+$`.

Empty output is rejected by this rule; there is no separate `output.required` rule.

### Empty Network Name (`network.name.required`)

The network name must be nonempty.

**Formal:** `C.Network ≠ ""`.

### Invalid Network Name (`network.name.invalid`)

A nonempty network name must start with a letter or number and contain only letters, numbers, underscores, dots, or dashes.

**Formal:** `C.Network = "" ∨ Match("^[a-zA-Z0-9][a-zA-Z0-9_.-]*$", C.Network)`.

### No Organizations (`organizations.required`)

At least one organization must be configured.

**Formal:** `|C.Organizations| ≥ 1`.

## Organizations and certificate authorities (8 rules)

### Empty Organization Name (`organization.name.required`)

**Formal:** `∀ o ∈ C.Organizations, o.Name ≠ ""`.

### Empty Organization Domain (`organization.domain.required`)

**Formal:** `∀ o ∈ C.Organizations, o.Domain ≠ ""`.

### Invalid Domain (`domain.invalid`)

Each nonempty organization domain must contain at least two dot-separated labels. Each label contains 1–63 ASCII letters, digits, or hyphens, starting and ending with a letter or digit. Matching is case-insensitive; there is no separate total-domain-length check.

**Formal:** A nonempty domain must match `^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+)$`.

### Invalid Organization Users (`organization.users.invalid`)

The user count cannot be negative; zero is accepted.

**Formal:** `∀ o ∈ C.Organizations, o.Users ≥ 0`.

### Invalid Certificate Authority Port (`certificate-authority.port.invalid`)

**Formal:** `∀ o ∈ C.Organizations, OptionalPort(o.CertificateAuthority.ExposePort)`.

### Duplicate Organization Name (`organization.name.duplicate`)

Organization names must be unique across the configuration, including repeated empty names. Empty names are also rejected by the required-name rule.

**Formal:** For distinct organization entries `o₁` and `o₂`, `o₁.Name ≠ o₂.Name`.

### Duplicate Organization Domain (`organization.domain.duplicate`)

Nonempty organization domains must be unique across the configuration. Comparison is case-sensitive even though domain syntax matching is case-insensitive.

**Formal:** For distinct organizations with nonempty domains, `o₁.Domain ≠ o₂.Domain`.

### Multiple Bootstrap Organizations (`organization.bootstrap.multiple`)

At most one organization may have `Bootstrap = true`. This check accepts zero bootstrap organizations, despite its error detail saying “exactly one”. Configuration defaulting normally selects an organization with orderers if none is marked.

**Formal:** `|{o ∈ C.Organizations : o.Bootstrap}| ≤ 1`.

## Peers (7 rules)

### Empty Peer Name (`peer.name.required`)

**Formal:** Every configured peer has `p.Name ≠ ""`.

### Empty Peer Subdomain (`peer.subdomain.required`)

Only presence is checked; this rule does not validate hostname syntax.

**Formal:** Every configured peer has `p.Subdomain ≠ ""`.

### Invalid Peer Port (`peer.port.invalid`)

**Formal:** Every configured peer satisfies `OptionalPort(p.ExposePort)`.

### Invalid Peer Internal Port (`peer.internal-port.invalid`)

**Formal:** Every configured peer satisfies `OptionalPort(p.Port)`.

### Duplicate Peer Name (`peer.name.duplicate`)

Nonempty peer names must be unique within their organization. Reusing a name in another organization is accepted.

**Formal:** For distinct peers in the same organization with nonempty names, `p₁.Name ≠ p₂.Name`.

### Duplicate Peer Subdomain (`peer.subdomain.duplicate`)

Nonempty peer subdomains must be unique within their organization. This check does not compare peers with orderers.

**Formal:** For distinct peers in the same organization with nonempty subdomains, `p₁.Subdomain ≠ p₂.Subdomain`.

### Invalid Peer Version (`peer.version.invalid`)

A specified peer version must meet the stricter minimum required by the channel and application capabilities. Empty versions are accepted by validation.

**Formal:** `p.Version = "" ∨ ParsedVersion(p.Version) ≥ max(MinBinaryVersion[C.Capabilities.Channel], MinBinaryVersion[C.Capabilities.Application])`.

The comparison uses the numeric parsing behavior described below, not strict semantic-version validation.

## Orderers (7 rules)

### Empty Orderer Name (`orderer.name.required`)

**Formal:** Every configured orderer has `ord.Name ≠ ""`.

### Empty Orderer Subdomain (`orderer.subdomain.required`)

Only presence is checked; this rule does not validate hostname syntax or subdomain uniqueness.

**Formal:** Every configured orderer has `ord.Subdomain ≠ ""`.

### Invalid Orderer Port (`orderer.port.invalid`)

**Formal:** Every configured orderer satisfies `OptionalPort(ord.ExposePort)`.

### Invalid Orderer Internal Port (`orderer.internal-port.invalid`)

**Formal:** Every configured orderer satisfies `OptionalPort(ord.Port)`.

### Duplicate Orderer Name (`orderer.name.duplicate`)

Nonempty orderer names must be unique within their organization. Reusing a name in another organization is accepted.

**Formal:** For distinct orderers in the same organization with nonempty names, `ord₁.Name ≠ ord₂.Name`.

### Invalid Orderer Version (`orderer.version.invalid`)

A specified orderer version must meet the stricter minimum required by the channel and orderer capabilities. Empty versions are accepted by validation.

**Formal:** `ord.Version = "" ∨ ParsedVersion(ord.Version) ≥ max(MinBinaryVersion[C.Capabilities.Channel], MinBinaryVersion[C.Capabilities.Orderer])`.

The comparison uses the numeric parsing behavior described below, not strict semantic-version validation.

### No Orderer Topology (`orderer.topology.required`)

At least one orderer must exist anywhere in the configuration.

**Formal:** `Σ |o.Orderers| ≥ 1`, summed over all configured organizations.

## Profiles (7 rules)

### Empty Profile Name (`profile.name.required`)

**Formal:** `∀ pr ∈ C.Profiles, pr.Name ≠ ""`.

### Duplicate Profile Name (`profile.name.duplicate`)

Nonempty profile names must be unique across the configuration.

**Formal:** For distinct profiles with nonempty names, `pr₁.Name ≠ pr₂.Name`.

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

## Channels (5 rules)

### Empty Channel Name (`channel.name.required`)

**Formal:** `∀ ch ∈ C.Channels, ch.Name ≠ ""`.

### Empty Channel Profile (`channel.profile.required`)

**Formal:** `∀ ch ∈ C.Channels, ch.Profile ≠ ""`.

### Invalid Channel Name (`channel.name.invalid`)

Channel names must contain 1–249 characters, start with a lowercase ASCII letter, and otherwise contain only lowercase ASCII letters, digits, dots, or dashes. Empty names also fail this rule.

**Formal:** `∀ ch ∈ C.Channels, Match("^[a-z][a-z0-9.-]{0,248}$", ch.Name)`.

### Duplicate Channel Name (`channel.name.duplicate`)

Nonempty channel names must be unique across the configuration.

**Formal:** For distinct channels with nonempty names, `ch₁.Name ≠ ch₂.Name`.

### Undefined Channel Profile (`channel.profile.undefined`)

Each nonempty channel profile reference must match a defined nonempty profile name. Empty references are handled by the required-profile rule.

**Formal:** `ch.Profile = "" ∨ ∃ pr ∈ C.Profiles : pr.Name = ch.Profile`.

## Chaincodes (5 rules)

These rules apply to each entry in each channel's `Chaincodes` list.

### Empty Chaincode Name (`chaincode.name.required`)

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, cc.Name ≠ ""`.

### Empty Chaincode Path (`chaincode.path.required`)

The source path must be nonempty. This rule does not check existence or source contents.

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, cc.Path ≠ ""`.

### Empty Chaincode Version (`chaincode.version.required`)

The version must be nonempty. No version-format check is applied.

**Formal:** `∀ ch ∈ C.Channels, ∀ cc ∈ ch.Chaincodes, cc.Version ≠ ""`.

### Unsupported Chaincode Language (`chaincode.language.unsupported`)

The language name must be empty or exactly one of the supported values. Configuration defaulting assigns `golang` when empty.

**Formal:** `cc.Language.Name ∈ {"", "golang", "java", "node"}`.

### Duplicate Chaincode Name (`chaincode.name.duplicate`)

Nonempty chaincode names must be unique within a channel. Reusing a name in another channel is accepted.

**Formal:** For distinct chaincodes in the same channel with nonempty names, `cc₁.Name ≠ cc₂.Name`.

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

## Binary-version comparison behavior

`validateBinary` accepts an empty version. Otherwise, it splits the version on dots and scans up to the first three components with `fmt.Sscanf(component, "%d", ...)`, into an initially zero-filled integer triplet. Scan errors are ignored; extra components are ignored. It compares that triplet lexicographically against the minimum version's triplet.

Consequently, this is a minimum numeric-version check, not a syntax check: malformed values with numeric prefixes can pass. For supported capabilities, the strictest minimum is selected using their registry order: `V2_0 < V2_5 < V3_0`. Unsupported capabilities are rejected by the separate capability rules.
