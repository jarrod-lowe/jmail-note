// These are the tests of putManifest, a call of the API core. The pipeline runs them against each environment after it has
// deployed it. To run them yourself:
//
//	rdk-managed/pipeline/deploy-tests.sh <environment>
package smoke_test

import (
	"net/http"
	"testing"

	"github.com/jarrod-lowe/jmail-note/internal/note"
	"github.com/jarrod-lowe/jmail-note/rdk-managed/deploy-tests/smoke"
)

// notes is the request that the function makes each hour.
func notes(t *testing.T) smoke.CorePutManifestRequest {
	t.Helper()
	manifest, err := note.Manifest()
	if err != nil {
		t.Fatal(err)
	}
	return smoke.CorePutManifestRequest{Type: note.Type, Body: manifest}
}

// This does what the function's next run would, so it can run anywhere. A change counts from now on, and not up to an hour
// later, and the deployment fails if core refuses it.
func TestCorePutManifestTakesNotes(t *testing.T) {
	reply := smoke.Core(t).PutManifest(notes(t))
	reply.Answered()
	if reply.Status != http.StatusNoContent {
		t.Errorf("the status is %d, not 204", reply.Status)
	}
}

// AWS refuses a request that is not signed, and the function never gets it.
func TestCorePutManifestRefusesUnsigned(t *testing.T) {
	smoke.Core(t).Unsigned().PutManifest(notes(t)).Refused()
}

// This project may register only notes, so AWS refuses any other type.
func TestCorePutManifestRefusesAnotherType(t *testing.T) {
	request := notes(t)
	request.Type = "madeup"
	smoke.Core(t).WithoutRetry().PutManifest(request).Refused()
}
