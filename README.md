# Fabric Network Orchestrator (FNO)

## Overview

Fabric Network Orchestrator (FNO) is a command-line tool and supporting domain-specific language (DSL) for specifying, validating, and deploying local Hyperledger Fabric networks.

FNO enables developers and researchers to describe Hyperledger Fabric topologies using a declarative specification rather than manually managing configuration files, certificates, deployment scripts, and chaincode lifecycle operations. Before deployment, specifications are validated against a set of formal validation constraints to detect configuration errors early.

The tool supports:

- Network specification through YAML, JSON, and TOML files
- Configuration validation
- Hyperledger Fabric artefact generation
- Certificate and MSP generation
- Network deployment and management
- Chaincode lifecycle management

FNO is primarily intended for:

- Research and experimentation
- Rapid prototyping
- Educational environments
- Local Hyperledger Fabric deployments

## Key Features

- Declarative network specification
- Validation of network configurations before deployment
- Support for channels, organisations, peers, orderers, and chaincodes
- Automated generation of Hyperledger Fabric artefacts
- Automated network provisioning
- Cross-platform execution
- No dependency on external Hyperledger Fabric CLI scripts

## Installation

### Using Prebuilt Binaries

Download the latest release from:

https://github.com/gca-research-group/fabric-network-orchestrator/releases

### Building from Source

Requirements:

- Docker
- Go 1.26 or later

> [!IMPORTANT]
> FNO's Docker-backed lifecycle commands require `sudo`. Hyperledger Fabric containers run as the root user and write to bind-mounted host directories, so generated files may be owned by root. Artefact generation and the developer-oriented Go commands below do not require elevated privileges.

```bash
git clone https://github.com/gca-research-group/fabric-network-orchestrator
cd fabric-network-orchestrator

go mod tidy
```

## Command Workflow

### Complete Deployment

```bash
sudo fno deploy --config samples/minimal-network.yml
```

Loads and validates the configuration once, then generates artifacts, deploys the network, and deploys configured chaincodes in sequence. The artifact output directory must be empty. Deployment stops at the first failure and reports the failed stage; completed stages are preserved. Use the individual commands below to resume after fixing a failure, such as `sudo fno chaincode deploy` when only chaincode deployment failed.

### Generate Artefacts

```bash
fno artifacts generate --config samples/minimal-network.yml
```

Generates:

- Channel configuration artefacts
- Docker Compose descriptors

### Deploy a Network

```bash
sudo fno network deploy --config samples/minimal-network.yml
```

This command performs:

1. Configuration validation
2. Identity generation (certificates, MSP structures, and TLS material)
3. Genesis block generation
4. Network provisioning
5. Channel creation and joining

Generate artifacts before running this command. Deploy chaincodes separately afterward, or use `sudo fno deploy` for the complete workflow.

### Manage Network Lifecycle

```bash
sudo fno network up --config samples/minimal-network.yml
sudo fno network down --config samples/minimal-network.yml
```

### Deploy Chaincodes

```bash
sudo fno chaincode deploy --config samples/minimal-network.yml
```

### Clean Generated Artefacts

```bash
sudo fno artifacts clean --config samples/minimal-network.yml
```

## Configuration Example

```yaml
output: output/minimal-network
network: minimal-network

capabilities:
  channel: V2_0
  orderer: V2_0
  application: V2_5

organizations:
  - name: Org1
    domain: org1.minimal-network.com
    bootstrap: true
    orderers:
      - name: Orderer
        subdomain: orderer
    peers:
      - name: Peer0
        subdomain: peer0
        isAnchor: true

  - name: Org2
    domain: org2.minimal-network.com
    peers:
      - name: Peer0
        subdomain: peer0
        isAnchor: true

profiles:
  - name: DefaultProfile
    organizations:
      - Org1
      - Org2

channels:
  - name: defaultchannel
    profile: DefaultProfile
```

For organisation and profile policies, see the [policy configuration reference](docs/policies.md) and [complete policy example](samples/network-with-policies.yml).

## Validation Constraints

FNO validates specifications before deployment using the following 54 rules. The rule ID is included in each validation error. See [the validation reference](rules.md) and [policy configuration reference](docs/policies.md) for detailed semantics.

| Index | Area | Rule ID | Constraint |
| --- | --- | --- | --- |
| 1 | Output | `output.directory-name.invalid` | The output path must contain valid directory names. |
| 2 | Network | `network.name.invalid` | Network names must be nonblank and compatible with generated Docker resources. |
| 3 | Organizations | `organizations.required` | At least one organization must be defined. |
| 4 | Organizations | `organization.name.required` | Every organization must have a nonblank name. |
| 5 | Organizations | `organization.domain.duplicate` | Organization domains must be unique. |
| 6 | Organizations | `organization.users.invalid` | Organization user counts cannot be negative. |
| 7 | Organizations | `domain.invalid` | Organization domains must be nonblank, valid DNS domain names. |
| 8 | Organizations | `organization.name.duplicate` | Organization names must be unique. |
| 9 | Organizations | `organization.bootstrap.multiple` | At most one organization may be marked as bootstrap. |
| 10 | Organizations | `organization.orderer-policies.invalid` | Ordering policies require an organization containing orderers. |
| 11 | Certificate authorities | `certificate-authority.port.invalid` | Explicit CA exposed ports must be in the TCP range. |
| 12 | Peers | `peer.name.required` | Every peer must have a nonblank name. |
| 13 | Peers | `peer.subdomain.required` | Every peer must have a nonblank subdomain. |
| 14 | Peers | `peer.name.duplicate` | Peer names must be unique within an organization. |
| 15 | Peers | `peer.subdomain.duplicate` | Peer subdomains must be unique within an organization. |
| 16 | Peers | `peer.port.invalid` | Explicit peer exposed ports must be in the TCP range. |
| 17 | Peers | `peer.internal-port.invalid` | Explicit peer internal ports must be in the TCP range. |
| 18 | Peers | `peer.version.invalid` | A configured peer version must contain one to three numeric components and satisfy the stricter minimum required by the channel and application capabilities. |
| 19 | Orderers | `orderer.name.required` | Every orderer must have a nonblank name. |
| 20 | Orderers | `orderer.subdomain.required` | Every orderer must have a nonblank subdomain. |
| 21 | Orderers | `orderer.name.duplicate` | Orderer names must be unique within an organization. |
| 22 | Orderers | `orderer.port.invalid` | Explicit orderer exposed ports must be in the TCP range. |
| 23 | Orderers | `orderer.internal-port.invalid` | Explicit orderer internal ports must be in the TCP range. |
| 24 | Orderers | `orderer.version.invalid` | A configured orderer version must contain one to three numeric components and satisfy the stricter minimum required by the channel and orderer capabilities. |
| 25 | Profiles | `profile.orderers.required` | Each profile must include at least one organization with an orderer. |
| 26 | Chaincodes | `chaincode.name.required` | Every chaincode must have a nonblank name. |
| 27 | Chaincodes | `chaincode.path.required` | Every chaincode must have a nonblank source path. |
| 28 | Chaincodes | `chaincode.version.required` | Every chaincode must have a nonblank version. |
| 29 | Chaincodes | `chaincode.name.duplicate` | Chaincode names must be unique within a channel. |
| 30 | Chaincodes | `chaincode.language.unsupported` | Chaincode language must be empty, `golang`, `java`, or `node`. |
| 31 | Profiles | `profile.name.required` | Every profile must have a nonblank name. |
| 32 | Profiles | `profile.name.duplicate` | Profile names must be unique. |
| 33 | Profiles | `profile.organizations.required` | Every profile must reference at least one organization. |
| 34 | Profiles | `profile.consensus-type.invalid` | Consensus type must be empty, `etcdraft`, or `BFT`. |
| 35 | Profiles | `profile.bft.fault-tolerance.invalid` | Defaulted BFT tolerance must be nonnegative. |
| 36 | Profiles | `profile.bft.orderers.insufficient` | BFT requires at least `3 * faultTolerance + 1` global orderers. |
| 37 | Profiles | `profile.organization.undefined` | Every organization referenced by a profile must be defined. |
| 38 | Channels | `channel.name.invalid` | Channel names must be nonblank and follow Hyperledger Fabric naming restrictions. |
| 39 | Channels | `channel.name.duplicate` | Channel names must be unique. |
| 40 | Channels | `channel.profile.required` | Every channel must reference a profile. |
| 41 | Channels | `channel.profile.undefined` | Every referenced channel profile must be defined. |
| 42 | Capabilities | `capability.channel.unsupported` | Channel capability must be `V2_0`, `V2_5`, or `V3_0`. |
| 43 | Capabilities | `capability.application.unsupported` | Application capability must be `V2_0`, `V2_5`, or `V3_0`. |
| 44 | Capabilities | `capability.orderer.unsupported` | Orderer capability must be `V2_0`, `V2_5`, or `V3_0`. |
| 45 | Networking | `exposed-port.conflict` | Positive exposed ports must be unique across CAs, peers, and orderers. |
| 46 | Policies | `policy.name.invalid` | Policy names must follow Fabric policy naming restrictions. |
| 47 | Policies | `policy.type.invalid` | Every policy must specify type `Signature` or `ImplicitMeta`. |
| 48 | Policies | `policy.type.unsupported` | Organization policies support only `Signature`. |
| 49 | Policies | `policy.rule.invalid` | Every policy must specify a nonblank rule with valid syntax for its type. |
| 50 | Policies | `policy.msp-id.undefined` | Signature policies must reference defined MSP identifiers. |
| 51 | Policies | `policy.msp-id.out-of-scope` | Referenced MSP identifiers must belong to the policy's allowed scope. |
| 52 | Policies | `policy.sub-policy.undefined` | ImplicitMeta subordinate policies must exist in at least one immediate child group. |
| 53 | Orderers | `orderer.subdomain.duplicate` | Orderer subdomains must be unique within an organization. |
| 54 | Chaincodes | `chaincode.path.invalid` | Every nonblank source path must resolve to an accessible directory. |

Invalid configurations are rejected before artefacts are generated or infrastructure is provisioned.

BFT profiles can specify their requested Byzantine fault tolerance:

```yaml
consensus:
  type: BFT
  bft:
    faultTolerance: 1
```

For BFT, an omitted `bft` block or `faultTolerance` defaults to `1`, requiring at least four orderers. Explicit `0` is preserved and requires at least one. An omitted consensus type defaults to Raft (`etcdraft`); Raft discards supplied BFT options. Existing BFT configurations with fewer than four orderers must explicitly request zero tolerance.

## Experiment Runner

The developer-only runner generates mutated configurations from a valid seed and checks whether validation reports the expected rule IDs. Each scenario selects one operator per rule from compatible rule groups (three mutations by default).

Run from the repository root:

```bash
go run ./cmd/experiment-runner seed generate --output seed.yaml
go run ./cmd/experiment-runner generate --seed seed.yaml --mutation-count 3 --output output
go run ./cmd/experiment-runner validate --output output
```

See the [experiment runner guide](docs/experiment-runner.md) for mutations performed by each operator, output formats, and command options.

## Samples

Network and chaincode samples are available in:

- [samples](./samples/)
- [chaincodes](./samples/chaincodes) — Go, Java, and Node.js examples. `samples/network-with-chaincode.yml` deploys all three asset contracts as `Asset`, `AssetJava`, and `AssetNode`; each exposes `CreateAsset(id, owner, value)`, `ReadAsset(id)`, and `TransferAsset(id, newOwner)`. Configure `language.name` as `golang`, `java`, or `node` (`golang` is the default). Each sample directory needs a unique final path component because the tools container mounts chaincode by that name.

## Alternative Tools

- [Fablo](https://github.com/hyperledger-labs/fablo) is a configurable Docker-based tool for running Hyperledger Fabric networks for local development, continuous integration, and experimentation.
- [Fabric Test Network](https://hyperledger-fabric.readthedocs.io/en/latest/test_network.html) is the official sample network for learning about Fabric and testing smart contracts and applications. It is intended for education and testing, not as a production deployment template.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Contact

For any questions or issues, please open an issue on GitHub or contact the maintainers.
