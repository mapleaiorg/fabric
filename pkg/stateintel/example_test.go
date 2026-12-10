// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel_test

import (
	"fmt"

	"github.com/mapleaiorg/fabric/pkg/stateintel"
)

// ExampleEvaluator_Evaluate shows the complete evaluation flow: decode an
// intent, decode the state snapshot and the authority evidence, evaluate, and
// branch on the verdict. The evaluation is deterministic, so the printed output
// is stable.
func ExampleEvaluator_Evaluate() {
	intentYAML := []byte(`
apiVersion: stateintel.mapleai.io/v1
id: transfer-asset-001
channel: supplychain
chaincode: assetcc
function: TransferAsset
reads: [asset:A.owner]
authority:
  requiredMSPs: [Org1MSP]
preconditions:
  - key: asset:A.owner
    op: "="
    value: alice
effects:
  - op: set
    key: asset:A.owner
    value: bob
`)
	intent, err := stateintel.DecodeIntent(intentYAML)
	if err != nil {
		panic(err)
	}
	stateJSON := []byte(`{"channel":"supplychain","keys":{"asset:A.owner":"alice"}}`)
	state, err := stateintel.DecodeState(stateJSON)
	if err != nil {
		panic(err)
	}
	signersYAML := []byte("- subject: alice@org1.example.com\n  mspId: Org1MSP\n  roles: [endorser]\n")
	signers, err := stateintel.DecodeSigners(signersYAML)
	if err != nil {
		panic(err)
	}
	evaluator, err := stateintel.NewEvaluator(stateintel.DefaultPolicy())
	if err != nil {
		panic(err)
	}

	decision, err := evaluator.Evaluate(intent, stateintel.Environment{
		State:   state,
		Signers: signers,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(decision.Verdict, decision.RiskScore)
	fmt.Println(decision.Reasons[len(decision.Reasons)-1].Code)
	// Output:
	// ALLOW 15
	// verdict.summary
}
