# Experiment Runner

Run commands from the repository root. See the [README](../README.md) for the project overview.

The developer-only experiment runner is implemented under [`internal/experiment`](../internal/experiment/) and launched from [`cmd/experiment-runner`](../cmd/experiment-runner/):

- `cli` wires the Cobra commands in small modules; the executable entry point only calls `cli.Execute()`.
- `generator` contains mutation operators for configuration validation rules. Each operator starts from a valid seed configuration, introduces a targeted fault, and records the expected rule ID. Scenarios combine compatible rule groups (three by default), with at most one mutation selected from each group; structurally incompatible mutations are explicitly excluded.
- `runner` streams the generated manifest, reconstructs each scenario in memory from the embedded seed and recorded mutations, and checks that the reported validation rules include all mutations expected for that scenario.

## Operator coverage and scenario counts

There are **127 mutation operators across 53 validation rules**. An operator is one fault variant; a scenario is one validation test containing several mutations. The catalog below describes each available mutation operator. Use the bundled seed for coverage of every operator.

| Mutations per scenario | Scenarios (validation tests) | Operator applications |
| --- | --- | --- |
| 1 | 127 | 127 |
| 2 | 7,586 | 15,172 |
| 3 (default) | 286,492 | 859,476 |

These exact totals come from the current generator registry and its compatibility checks. Validation executes one test per manifest row, not one test per operator application. The metadata field `mutationOperatorsUsed` counts applications across all scenarios; it is not the number of distinct available operators.

Print exact counts for every mutation count without a seed or any file writes:

```bash
go run ./cmd/experiment-runner count
```

The counter uses a memoized conflict-graph recurrence with interchangeable operators grouped into weighted vertices and disconnected components counted separately. Arbitrary-precision integers keep large totals exact. Generation uses the same counter for progress totals and reports an error if a total cannot fit its platform-sized `int` counters. Counting does not generate or validate configurations; these are manifest-row counts, not deduplicated YAML counts. Any seed accepted by generation must support every registered operator.

| Mutation count | Exact scenarios |
| --- | ---: |
| ≤ 0 | 0 |
| 1 | 127 |
| 2 | 7,586 |
| 3 | 286,492 |
| 4 | 7,711,501 |
| 5 | 157,810,801 |
| 6 | 2,556,262,306 |
| 7 | 33,689,368,054 |
| 8 | 368,508,449,042 |
| 9 | 3,396,069,006,005 |
| 10 | 26,674,995,922,838 |
| 11 | 180,208,626,753,855 |
| 12 | 1,054,669,324,781,816 |
| 13 | 5,377,873,695,011,570 |
| 14 | 24,000,612,871,896,412 |
| 15 | 94,076,463,058,443,716 |
| 16 | 324,744,513,626,646,005 |
| 17 | 989,071,314,543,461,330 |
| 18 | 2,661,067,852,801,376,936 |
| 19 | 6,327,834,327,191,749,175 |
| 20 | 13,297,485,823,138,801,891 |
| 21 | 24,674,924,654,675,437,771 |
| 22 | 40,370,900,450,035,435,954 |
| 23 | 58,107,724,689,746,188,068 |
| 24 | 73,351,813,159,552,670,784 |
| 25 | 80,878,277,167,839,468,828 |
| 26 | 77,485,316,659,290,671,040 |
| 27 | 64,071,539,232,659,842,752 |
| 28 | 45,337,147,352,716,219,776 |
| 29 | 27,151,977,662,232,706,944 |
| 30 | 13,565,723,450,339,238,912 |
| 31 | 5,545,862,876,789,028,864 |
| 32 | 1,805,778,497,741,285,376 |
| 33 | 450,086,385,572,895,744 |
| 34 | 80,595,204,908,507,136 |
| 35 | 9,225,865,281,798,144 |
| 36 | 506,859,413,372,928 |
| ≥ 37 | 0 |

The current registry has 53 groups, but at most 36 can be selected compatibly. Existing generator behavior clamps mutation counts above 53 to 53 and produces no rows for nonpositive counts. The count command preserves those semantics.

### Seed support and rule changes

Generation first checks that every registered operator can mutate the selected valid seed and trigger its declared rule. Missing targets and unsupported topologies are rejected before the corpus is written. The bundled seed is the reference topology; additional ordering organizations are supported by the topology operators.

Empty and whitespace-only network names, organization domains, channel names, policy types, and policy rules now use their existing `invalid` rule IDs. The separate `network.name.required`, `organization.domain.required`, `channel.name.required`, `policy.type.required`, and `policy.rule.required` IDs have been removed. Other required string fields reject whitespace-only values. Regenerate older manifests: removed rule IDs are no longer accepted, and some operators now normalize topology differently. Existing indexes within surviving rule groups are retained; new variants are appended.

A mutation targets a rule but can also cause dependent errors. For example, removing every orderer can leave ImplicitMeta policies without child groups. The runner requires every expected rule to be reported and permits additional errors. Mutation counts therefore describe selected operators, not the number of returned validation errors.

### Mutations performed by each operator

Rule indexes match the README validation table. Operator indexes are zero-based and match the `operatorIndex` stored in each scenario manifest. Each row describes one registered operator, including any supporting topology changes. Targets refer to the seed names; channel and chaincode lookup falls back to the first entry when the named entry is absent. CA means certificate authority. Policy operators create or update the named policy entry and set both its type and rule.

| Rule index | Rule ID | Operator index | Mutation |
| --- | --- | --- | --- |
| 1 | `output.directory-name.invalid` | 0 | Set `output` to `""`. |
| 1 | `output.directory-name.invalid` | 1 | Set `output` to `"."`. |
| 1 | `output.directory-name.invalid` | 2 | Set `output` to `".."`. |
| 1 | `output.directory-name.invalid` | 3 | Set `output` to `"foo:bar"`. |
| 1 | `output.directory-name.invalid` | 4 | Set `output` to `"generated/bad?name"`. |
| 1 | `output.directory-name.invalid` | 5 | Set `output` to `"/"` (separators without a directory name). |
| 2 | `network.name.invalid` | 0 | Set `network` to `"bad network"`. |
| 2 | `network.name.invalid` | 1 | Set `network` to `"_network"`. |
| 2 | `network.name.invalid` | 2 | Set `network` to `""`. |
| 2 | `network.name.invalid` | 3 | Set `network` to `" "` (whitespace only). |
| 3 | `organizations.required` | 0 | Clear the entire `organizations` list. |
| 4 | `organization.name.required` | 0 | Set Org1's `name` to `""`. |
| 4 | `organization.name.required` | 1 | Set Org1's `name` to `" "` (whitespace only). |
| 5 | `organization.domain.duplicate` | 0 | Copy Org1's domain into Org2's `domain`. |
| 6 | `organization.users.invalid` | 0 | Set Org1's `users` to `-1`. |
| 7 | `domain.invalid` | 0 | Set Org1's `domain` to `"invalid_domain"`. |
| 7 | `domain.invalid` | 1 | Set Org1's `domain` to `"localhost"`. |
| 7 | `domain.invalid` | 2 | Set Org1's `domain` to `"-org.example.com"`. |
| 7 | `domain.invalid` | 3 | Set Org1's `domain` to `"org-.example.com"`. |
| 7 | `domain.invalid` | 4 | Set Org1's `domain` to `"org..example.com"`. |
| 7 | `domain.invalid` | 5 | Set Org1's `domain` to 64 `a` characters followed by `.example.com`. |
| 7 | `domain.invalid` | 6 | Set Org1's `domain` to `""`. |
| 7 | `domain.invalid` | 7 | Set Org1's `domain` to `" "` (whitespace only). |
| 8 | `organization.name.duplicate` | 0 | Rename Org2 to `Org1`. |
| 9 | `organization.bootstrap.multiple` | 0 | Set `bootstrap` to `true` on both Org1 and Org2. |
| 10 | `organization.orderer-policies.invalid` | 0 | Clear Org2's orderer list, then add its ordering Signature policy `NoOrderingMembership` with rule `OR('Org2OrdererMSP.admin')`. |
| 11 | `certificate-authority.port.invalid` | 0 | Set Org1's certificate authority `exposePort` to `-1`. |
| 11 | `certificate-authority.port.invalid` | 1 | Set Org1's certificate authority `exposePort` to `65536`. |
| 12 | `peer.name.required` | 0 | Set Org1/Peer0's `name` to `""`. |
| 12 | `peer.name.required` | 1 | Set Org1/Peer0's `name` to `" "` (whitespace only). |
| 13 | `peer.subdomain.required` | 0 | Set Org1/Peer0's `subdomain` to `""`. |
| 13 | `peer.subdomain.required` | 1 | Set Org1/Peer0's `subdomain` to `" "` (whitespace only). |
| 14 | `peer.name.duplicate` | 0 | Append a clone of Org1's first peer, preserving its name; set the clone's `subdomain` to `peer1` and `exposePort` to `0`. |
| 15 | `peer.subdomain.duplicate` | 0 | Append a clone of Org1's first peer, preserving its subdomain; set the clone's `name` to `Peer1` and `exposePort` to `0`. |
| 16 | `peer.port.invalid` | 0 | Set Org1/Peer0 `exposePort` to `-1`. |
| 16 | `peer.port.invalid` | 1 | Set Org1/Peer0 `exposePort` to `65536`. |
| 17 | `peer.internal-port.invalid` | 0 | Set Org1/Peer0 `port` to `65536`. |
| 17 | `peer.internal-port.invalid` | 1 | Set Org1/Peer0 `port` to `-1`. |
| 18 | `peer.version.invalid` | 0 | Set Org1/Peer0's `version` to `1.4.0`. |
| 18 | `peer.version.invalid` | 1 | Set Org1/Peer0's `version` to `999oops`. |
| 18 | `peer.version.invalid` | 2 | Set Org1/Peer0's `version` to `3.0.0.1`. |
| 19 | `orderer.name.required` | 0 | Set Org1/Orderer's `name` to `""`. |
| 19 | `orderer.name.required` | 1 | Set Org1/Orderer's `name` to `" "` (whitespace only). |
| 20 | `orderer.subdomain.required` | 0 | Set Org1/Orderer's `subdomain` to `""`. |
| 20 | `orderer.subdomain.required` | 1 | Set Org1/Orderer's `subdomain` to `" "` (whitespace only). |
| 21 | `orderer.name.duplicate` | 0 | Append a clone of Org1's first orderer, preserving its name, setting its subdomain to `orderer1`, and setting its exposed port to `0`. |
| 22 | `orderer.port.invalid` | 0 | Set Org1/Orderer `exposePort` to `-1`. |
| 22 | `orderer.port.invalid` | 1 | Set Org1/Orderer `exposePort` to `65536`. |
| 23 | `orderer.internal-port.invalid` | 0 | Set Org1/Orderer `port` to `65536`. |
| 23 | `orderer.internal-port.invalid` | 1 | Set Org1/Orderer `port` to `-1`. |
| 24 | `orderer.version.invalid` | 0 | Set Org1/Orderer's `version` to `1.4.0`. |
| 24 | `orderer.version.invalid` | 1 | Set Org1/Orderer's `version` to `999oops`. |
| 24 | `orderer.version.invalid` | 2 | Set Org1/Orderer's `version` to `3.0.0.1`. |
| 25 | `profile.orderers.required` | 0 | Clear every organization's `orderers` list. |
| 26 | `chaincode.name.required` | 0 | Set defaultchannel/Asset's `name` to `""`. |
| 26 | `chaincode.name.required` | 1 | Set defaultchannel/Asset's `name` to `" "` (whitespace only). |
| 27 | `chaincode.path.required` | 0 | Set defaultchannel/Asset's `path` to `""`. |
| 27 | `chaincode.path.required` | 1 | Set defaultchannel/Asset's `path` to `" "` (whitespace only). |
| 28 | `chaincode.version.required` | 0 | Set defaultchannel/Asset's `version` to `""`. |
| 28 | `chaincode.version.required` | 1 | Set defaultchannel/Asset's `version` to `" "` (whitespace only). |
| 29 | `chaincode.name.duplicate` | 0 | Rename defaultchannel's `Product` chaincode to `Asset`. |
| 30 | `chaincode.language.unsupported` | 0 | Set defaultchannel/Asset's `language.name` to `python`. |
| 31 | `profile.name.required` | 0 | Set DefaultProfile's `name` to `""`. |
| 31 | `profile.name.required` | 1 | Set DefaultProfile's `name` to `" "` (whitespace only). |
| 32 | `profile.name.duplicate` | 0 | Append the first profile again to the `profiles` list. |
| 33 | `profile.organizations.required` | 0 | Clear DefaultProfile's `organizations` list. |
| 34 | `profile.consensus-type.invalid` | 0 | Set DefaultProfile's `consensus.type` to `raft`. |
| 35 | `profile.bft.fault-tolerance.invalid` | 0 | Set DefaultProfile's consensus to `BFT` with `bft.faultTolerance: -1`. |
| 36 | `profile.bft.orderers.insufficient` | 0 | Set DefaultProfile's consensus to `BFT` and its tolerance to the total number of orderers present when this operator runs. |
| 36 | `profile.bft.orderers.insufficient` | 1 | Set DefaultProfile to `BFT` with tolerance `0`, then clear every organization's orderer list. |
| 36 | `profile.bft.orderers.insufficient` | 2 | Set DefaultProfile to `BFT` with tolerance `1`; remove other organizations' orderers and trim or extend Org1's orderer list to exactly three. Added clones have distinct `BoundaryOrderer<N>` names, `boundaryorderer<N>` subdomains, and `exposePort: 0`. |
| 37 | `profile.organization.undefined` | 0 | Replace DefaultProfile's third organization reference with `MissingOrg`. |
| 38 | `channel.name.invalid` | 0 | Set defaultchannel's `name` to `DefaultChannel`. |
| 38 | `channel.name.invalid` | 1 | Set defaultchannel's `name` to `1channel`. |
| 38 | `channel.name.invalid` | 2 | Set defaultchannel's `name` to `"default channel"`. |
| 38 | `channel.name.invalid` | 3 | Set defaultchannel's `name` to `a` followed by 249 `b` characters (250 characters total). |
| 38 | `channel.name.invalid` | 4 | Set defaultchannel's `name` to `""`. |
| 38 | `channel.name.invalid` | 5 | Set defaultchannel's `name` to `" "` (whitespace only). |
| 39 | `channel.name.duplicate` | 0 | Append the first channel again to the `channels` list. |
| 40 | `channel.profile.required` | 0 | Set defaultchannel's `profile` to `""`. |
| 40 | `channel.profile.required` | 1 | Set defaultchannel's `profile` to `" "` (whitespace only). |
| 41 | `channel.profile.undefined` | 0 | Set defaultchannel's `profile` to `MissingProfile`. |
| 42 | `capability.channel.unsupported` | 0 | Set `capabilities.channel` to `""`. |
| 42 | `capability.channel.unsupported` | 1 | Set `capabilities.channel` to `"."`. |
| 42 | `capability.channel.unsupported` | 2 | Set `capabilities.channel` to `"abc"`. |
| 43 | `capability.application.unsupported` | 0 | Set `capabilities.application` to `""`. |
| 43 | `capability.application.unsupported` | 1 | Set `capabilities.application` to `"."`. |
| 43 | `capability.application.unsupported` | 2 | Set `capabilities.application` to `"abc"`. |
| 44 | `capability.orderer.unsupported` | 0 | Set `capabilities.orderer` to `""`. |
| 44 | `capability.orderer.unsupported` | 1 | Set `capabilities.orderer` to `"."`. |
| 44 | `capability.orderer.unsupported` | 2 | Set `capabilities.orderer` to `"abc"`. |
| 45 | `exposed-port.conflict` | 0 | Set both Org1/Peer0 and Org2/Peer0 `exposePort` to `17000` (including when their seed ports are unset). |
| 45 | `exposed-port.conflict` | 1 | Set Org1 CA and Org2 CA `exposePort` to `17000`. |
| 45 | `exposed-port.conflict` | 2 | Set Org1 CA and Org2/Peer0 `exposePort` to `17000`. |
| 45 | `exposed-port.conflict` | 3 | Set Org2 CA and Org1/Orderer `exposePort` to `17000`. |
| 45 | `exposed-port.conflict` | 4 | Set Org2/Peer0 and Org1/Orderer `exposePort` to `17000`. |
| 45 | `exposed-port.conflict` | 5 | Set Org1/Orderer and Org2/Orderer `exposePort` to `17000`; if Org2 has no orderers, first append a clone of Org1/Orderer. |
| 45 | `exposed-port.conflict` | 6 | Set Org1 CA and Org1/Peer0 `exposePort` to `17000`. |
| 46 | `policy.name.invalid` | 0 | Add an Org1 application Signature policy whose name is `Bad/Name`, with rule `OR('Org1MSP.admin')`. |
| 46 | `policy.name.invalid` | 1 | Add an Org1 application Signature policy whose name is `""` (an explicitly string-typed empty map key), with rule `OR('Org1MSP.admin')`. |
| 46 | `policy.name.invalid` | 2 | Add an Org1 application Signature policy whose name is `.`, with rule `OR('Org1MSP.admin')`. |
| 46 | `policy.name.invalid` | 3 | Add an Org1 application Signature policy whose name is `..`, with rule `OR('Org1MSP.admin')`. |
| 46 | `policy.name.invalid` | 4 | Add an Org1 application Signature policy whose name is 250 `a` characters, with rule `OR('Org1MSP.admin')`. |
| 46 | `policy.name.invalid` | 5 | Add an Org1 application Signature policy named `" "`, with rule `OR('Org1MSP.admin')`. |
| 47 | `policy.type.invalid` | 0 | Add Org1 application policy `InvalidType` with type `Unknown` and rule `OR('Org1MSP.admin')`. |
| 47 | `policy.type.invalid` | 1 | Add Org1 application policy `MissingType` with `type: ""` and rule `OR('Org1MSP.admin')`. |
| 47 | `policy.type.invalid` | 2 | Add Org1 application policy `MissingType` with `type: " "` and rule `OR('Org1MSP.admin')`. |
| 48 | `policy.type.unsupported` | 0 | Add Org1 application policy `UnsupportedType` with type `ImplicitMeta` and rule `ANY Readers`. |
| 49 | `policy.rule.invalid` | 0 | Add an Org1 application policy `InvalidRule` with type `Signature` and rule `OR('Org1MSP.admin'`. |
| 49 | `policy.rule.invalid` | 1 | Add a DefaultProfile channel policy `InvalidRule` with type `ImplicitMeta` and rule `QUORUM Readers`. |
| 49 | `policy.rule.invalid` | 2 | Add an Org1 application policy `InvalidRule` with type `Signature` and rule `XOR('Org1MSP.peer')`. |
| 49 | `policy.rule.invalid` | 3 | Add an Org1 application policy `InvalidRule` with type `Signature` and rule `OR('Org1MSP.bogus')`. |
| 49 | `policy.rule.invalid` | 4 | Add an Org1 application policy `InvalidRule` with type `Signature` and rule `OutOf(-1, 'Org1MSP.peer')`. |
| 49 | `policy.rule.invalid` | 5 | Add a DefaultProfile channel policy `InvalidRule` with type `ImplicitMeta` and rule `ANY`. |
| 49 | `policy.rule.invalid` | 6 | Add a DefaultProfile channel policy `InvalidRule` with type `ImplicitMeta` and rule `ANY Readers extra`. |
| 49 | `policy.rule.invalid` | 7 | Add a DefaultProfile channel policy `InvalidRule` with type `ImplicitMeta` and rule `ANY  Readers`. |
| 49 | `policy.rule.invalid` | 8 | Add a DefaultProfile channel policy `InvalidRule` with type `ImplicitMeta` and rule `ANY Bad/Name`. |
| 49 | `policy.rule.invalid` | 9 | Add Org1 application policy `MissingRule` with type `Signature` and `rule: " "` (one space). |
| 49 | `policy.rule.invalid` | 10 | Add Org1 application policy `MissingRule` with type `Signature` and `rule: ""`. |
| 50 | `policy.msp-id.undefined` | 0 | Add Org1 application Signature policy `UndefinedMSP` with rule `OR('MissingMSP.admin')`. |
| 51 | `policy.msp-id.out-of-scope` | 0 | Add Org1 application Signature policy `OutsideMSP` with rule `OR('Org2MSP.admin')`. |
| 51 | `policy.msp-id.out-of-scope` | 1 | Add Org1 application Signature policy `OutsideMSP` with rule `OR('Org1OrdererMSP.admin')`. |
| 51 | `policy.msp-id.out-of-scope` | 2 | Add Org1 orderer Signature policy `OutsideMSP` with rule `OR('Org1MSP.admin')`. |
| 51 | `policy.msp-id.out-of-scope` | 3 | Replace DefaultProfile's third organization reference with `Org1`, then add its application Signature policy `OutsideMSP` with rule `OR('Org3MSP.admin')`. |
| 52 | `policy.sub-policy.undefined` | 0 | Add DefaultProfile channel ImplicitMeta policy `MissingChild` with rule `ANY MissingSubPolicy`. |
| 52 | `policy.sub-policy.undefined` | 1 | Add Org1 application Signature policy `GrandchildOnly` with rule `OR('Org1MSP.admin')`, then DefaultProfile channel ImplicitMeta policy `MissingChild` with rule `ANY GrandchildOnly` (present only in a grandchild group). |
| 53 | `orderer.subdomain.duplicate` | 0 | Append a clone of Org1's first orderer, preserving its subdomain; set the clone's name to `Orderer1` and exposed port to `0`. |

## Commands and output reference

Run its verification tests with:

```bash
go test ./cmd/experiment-runner ./internal/experiment/...
```

Create a complete seed, generate the scenario corpus, and validate it in separate calls:

```bash
go run ./cmd/experiment-runner seed generate --output seed.yaml
go run ./cmd/experiment-runner generate --seed seed.yaml --mutation-count 3 --output output
go run ./cmd/experiment-runner validate --output output
```

`seed generate` writes a bundled, deterministic YAML example with every configuration field explicitly represented, including optional settings. It defaults to `seed.yaml`, creates missing parent directories, and refuses to overwrite an existing file unless `--force` is supplied. Empty strings represent unused optional settings and empty lists represent absent topology entries. The seed includes three organizations and the three repository sample chaincodes; their paths are relative to the repository root. It generates configuration only, not chaincode sources or network artefacts.

For `generate`, the `--seed` flag is required and selects the valid YAML configuration to mutate. Existing seeds such as `samples/network-with-chaincode.yml` can also be used. Use `--mutation-count` to change the number of mutations per scenario (the default is `3`) and `--output` to select the generated corpus directory (the default is `output`). Generation writes only the Zstandard-compressed scenario manifest to `<output-directory>/scenarios.parquet`; it does not create individual configuration files. The exact seed YAML is embedded once in the Parquet metadata, making the manifest self-contained. Each row has a nested `mutations` list whose entries contain the expected `rule` and zero-based `operatorIndex`, allowing the configuration to be reconstructed deterministically. Legacy manifests without the embedded seed are not accepted. Generation does not run verification or create or update `results.parquet`.

`validate` reads `scenarios.parquet` from `--output` (default `output`) and writes the Zstandard-compressed `<output-directory>/results.parquet`. For every row it clones the embedded seed, replays the recorded mutations, and validates the reconstructed YAML entirely in memory; no temporary configuration files are created. Aggregate counts remain in `metadata.json`. Validation needs neither the original seed nor a mutation count. Each result is `passed` when all expected rules are reported, `partial` when only some are reported, or `failed` when none are reported or the configuration cannot be processed. Missing rules are included in the result. Validation exits with a non-zero status when any scenario is partial or failed. Generation retains its existing corpus overwrite behavior; validation atomically replaces existing results.

Parquet-aware tools can query the files without loading the complete corpus. For example, DuckDB can join scenario definitions to their validation results:

```sql
SELECT s.scenario, s.mutations, r.status, r.missingRules, r.error
FROM read_parquet('output/scenarios.parquet') AS s
JOIN read_parquet('output/results.parquet') AS r USING (scenario);
```

Both phases process the corpus incrementally without retaining it in memory. Validation first counts manifest entries with a streaming read. Both `generate` and `validate` accept `--progress-interval N` to report progress every N scenarios (default `1000`; must be greater than zero). Start and completion are always reported.

Both commands also print UTC start and finish timestamps and elapsed duration, independently of the progress interval. Timing begins after argument validation, before reading the seed or counting the manifest, and ends after scenario/result files have been written. Elapsed duration uses Go's monotonic clock.

`<output>/metadata.json` records the current experiment using separate `generation` and `validation` sections. Each section contains:

- `parameters`: effective command flags, including defaults. Generation records `seed`, `mutationCount`, `output`, and `progressInterval`; validation records `output` and `progressInterval`.
- `workingDirectory`: the invocation's working directory, used to interpret relative paths.
- `startedAt` and `finishedAt`: UTC RFC3339 timestamps with fractional seconds when present.
- `durationSeconds`: elapsed duration in seconds.
- `status`: `running`, `succeeded`, or `failed`, plus `error` when the operation fails.

After generation completes, its section also records `total` and `mutationOperatorsUsed`; the latter is the total number of operator applications across all scenarios. After validation completes, its section records `total`, `passed`, `partial`, and `failed`. These validation counts are preserved even when partial or failed scenarios make the command fail.

The command first saves a `running` record without `finishedAt` or `durationSeconds`, then updates it when processing returns. Ordinary failures, including partial or failed verification scenarios, receive a completed `failed` record. Metadata writes use a temporary file in the output directory and rename it after the complete JSON has been closed. Metadata-write errors cause a nonzero exit and preserve any operation error.

Starting generation replaces the metadata and clears previous validation metadata. Validation preserves generation metadata and replaces only its own section; an existing corpus without metadata receives a validation-only record. Malformed existing metadata is rejected during validation. One output directory represents the latest experiment, with no run history. Concurrent commands targeting the same output directory are unsupported, and interrupted processes may leave a `running` record. `seed generate` does not produce metadata.

Subcommands are required: replace the former `experiment-runner --seed ...` invocation with `experiment-runner generate --seed ...`, followed by `experiment-runner validate --output ...`. Use `--help` at the root, on `seed`, or on any individual command for usage.

