# Policy configuration

FNO accepts named Hyperledger Fabric policies in YAML, JSON, and TOML. See the
[complete two-organisation example](../samples/network-with-policies.yml).

Organisation policies have independent `policies.application` and
`policies.orderer` maps. Profile policies have `policies.channel`,
`policies.application`, and `policies.orderer` maps. Each entry has a required
`type` and `rule`; its map key is its name:

```yaml
policies:
  application:
    Endorsement:
      type: ImplicitMeta
      rule: "ALL Endorsement"
    JointApproval:
      type: Signature
      rule: "AND('Org1MSP.peer', 'Org2MSP.peer')"
```

This example belongs to a profile. Organisation maps accept only `Signature`;
profile maps accept `Signature` and `ImplicitMeta`. Types and ImplicitMeta
operators are case-sensitive.

## Defaults and overrides

Omitted policies and empty maps preserve defaults. An entry replaces the entire
definition with that name in that group; missing `type` or `rule` is an error.
Additional names coexist with defaults. Overriding ordering `Admins` preserves
`BlockValidation`. Maps are independent across organisations, groups, and
profiles. Channels sharing a profile inherit its effective policies.

The effective legacy defaults remain:

| Group | Policies |
| --- | --- |
| Application organisation | Readers/Writers: `OR('<Name>MSP.member')`; Admins: `OR('<Name>MSP.admin')`; Endorsement: `OR('<Name>MSP.peer')` |
| Ordering organisation | Readers/Writers: `OR('<Name>OrdererMSP.member')`; Admins: `OR('<Name>OrdererMSP.admin')` |
| Channel | Readers/Writers/Admins: `ANY <policy name>` |
| Application | Readers/Writers/Admins: `ANY <policy name>`; Endorsement/LifecycleEndorsement: `ANY Endorsement` |
| Ordering | Readers/Writers/Admins: `ANY <policy name>`; BlockValidation: `ANY Writers` |

The previous constant named `MAJORITYKey` evaluated to `ANY`. This feature
preserves that generated behavior. Specify `MAJORITY` explicitly when desired.

## Signature rules and MSP scopes

Use native Fabric expressions, including nesting:

```text
OR('Org1MSP.admin')
AND('Org1MSP.peer', OR('Org2MSP.peer', 'Org3MSP.peer'))
OutOf(2, 'Org1MSP.peer', 'Org2MSP.peer', 'Org3MSP.peer')
```

Roles are `member`, `admin`, `client`, `peer`, and `orderer`. Fabric's native
parser determines valid expressions and thresholds. Validation does not prove
satisfiability: Fabric accepts some unsatisfiable thresholds, such as two over
one principal.

MSP IDs remain `<OrganizationName>MSP` for application membership and
`<OrganizationName>OrdererMSP` for ordering membership. They are not configurable,
and names inside expressions are never rewritten.

FNO imposes these scopes:

| Collection | Available MSPs |
| --- | --- |
| Organisation application | Its own application MSP |
| Organisation orderer | Its own ordering MSP |
| Profile application | Application MSPs of organisations listed by that profile |
| Profile orderer | Ordering MSPs of all organisations containing orderers |
| Profile channel | Union of its application and ordering MSPs |

These are FNO constraints, not universal Fabric restrictions. Existing membership
generation is preserved: every organisation has an application definition,
including organisations without peers. Only organisations containing orderers
have ordering definitions. Non-empty ordering policies without that membership
are rejected. Policies never create memberships or select nodes.

## ImplicitMeta and validation

Use exactly `<ANY|ALL|MAJORITY> <SubPolicyName>`, for example `ALL Endorsement`.
Application and ordering policies reference immediate organisation children.
Channel policies reference Application and Orderer groups, not organisations
directly. References are checked after defaults and overrides are resolved.
A reference absent from every child is rejected; partial presence is accepted
with Fabric's native semantics. The existing validation API has no warnings, so
partial presence produces no warning.

Names contain ASCII letters, digits, dots, or hyphens, are at most 249 characters,
and cannot be empty, `.` or `..`. Types and nonblank rules are required. Missing or blank types use
`policy.type.invalid`; missing or blank rules use `policy.rule.invalid`.
Validation rejects malformed rules, unsupported leaf policy types,
undefined/out-of-scope MSPs, and absent subordinate policies before artifact
generation or provisioning. Independent errors are collected with the owner,
group, and policy name. Duplicate policy keys are rejected during parsing in
all three encodings.

Generated `configtx.yml` contains complete effective maps with Fabric's `Type`
and `Rule` fields. It does not use recursive YAML merging for policies.
Formatting can differ from older artifacts while effective defaults remain equal.

## Chaincodes and runtime limits

Named policies are not automatically bound to resources. A chaincode can select
an application policy through the existing setting:

```yaml
channelConfigPolicy: /Channel/Application/JointApproval
```

The existing `signaturePolicy` option remains supported. Without either option,
FNO leaves endorsement selection to Fabric's effective application `Endorsement`
policy. Lifecycle approval and commit target participating peer organisations;
Fabric evaluates the configured `LifecycleEndorsement` policy.

FNO does not search for credentials or construct arbitrary satisfying signature
sets. Policies requiring unavailable identities or a different workflow may pass
validation and fail during deployment. Lifecycle errors include context and
Fabric diagnostics. Policies are never weakened. ACLs, custom modification
policies, and dynamic policy changes remain outside this feature.

## Verification

Run `go test ./...` for parsing, unit, artifact, workflow, and regression tests.

The opt-in integration suite requires Docker Linux containers, image registry
and Go dependency access, and resources for two peers, an orderer, CAs, and
chaincode containers. It creates and removes test network containers. Use a
dedicated development environment with no containers using the sample domains.
From PowerShell:

```powershell
$env:FNO_POLICY_INTEGRATION = '1'
go test -tags integration ./integration -run TestPolicyRuntime -count=1 -timeout 60m
Remove-Item Env:FNO_POLICY_INTEGRATION
```

It covers legacy defaults, both organisation roles, profile overrides and
isolation, and customised chaincode endorsement. Tests read live configuration
blocks and compare decoded policies, then check successful two-peer endorsement,
rejected single-peer endorsement, and resulting ledger state. Without the opt-in,
the suite skips. Compilation or skipping does not verify runtime enforcement.

Programmatic callers must call `config.ApplyDefaults` before validation and
generation; file loaders already do so. `config.ValidateConfig` resolves policy
defaults on a private copy. `validate.Config` consumes defaulted configuration.
