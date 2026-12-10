# peer version

The `peer version` command displays the version information of the peer. It
displays the distribution name, version, Commit SHA, Go version,
OS/architecture, and chaincode information. For example:

```
 peer:
  Distribution: MapleAI Fabric
  Version: 2.1.0
  Commit SHA: b78d79b
  Go version: go1.14.1
  OS/Arch: linux/amd64
  Chaincode:
   Base Docker Label: org.hyperledger.fabric
   Docker Namespace: mapleai
```

On MapleAI Fabric, the `Distribution` line identifies this build as MapleAI
Fabric and the default Docker namespace for images built from this repository is
`mapleai`. The `orderer`, `configtxgen`, `configtxlator`, and `cryptogen`
binaries print the same `Distribution` line in their version output. The base
Docker label remains `org.hyperledger.fabric` for chaincode compatibility with
the Fabric ecosystem.

## Syntax

The `peer version` command takes no arguments.
