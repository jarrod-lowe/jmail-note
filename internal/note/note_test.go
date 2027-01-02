package note_test

import (
	"reflect"
	"testing"

	"github.com/jarrod-lowe/jmail-core/contract"

	"github.com/jarrod-lowe/jmail-note/internal/note"
)

// Manifest checks it against the contract. This is what was agreed with the owner, and what the contract can't know.
func TestManifest(t *testing.T) {
	m, err := note.Manifest()
	if err != nil {
		t.Fatal(err)
	}
	want := contract.Manifest{
		Type: note.Type, ContractVersion: contract.Version, Icon: contract.IconPen, Tone: contract.TonePrivate,
		Audience:  contract.AudienceAccount, // core never lets this change
		Summarise: true,
		Compose: &contract.Compose{Finish: contract.FinishSave, Fields: []contract.Field{{
			Field: contract.FieldText, Kind: contract.KindOfText, Required: true, Formats: []contract.Format{contract.FormatPlain},
		}}},
		Words: map[string]map[string]string{"en": {
			contract.PhraseName:                      "Note",
			contract.PhraseCount:                     "{count, plural, one {# note} other {# notes}}",
			contract.PhraseCreate:                    "Write a note",
			contract.PhraseFinish:                    "Save note",
			contract.PhraseField(contract.FieldText): "Note",
		}},
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("the manifest is %+v, not %+v", m, want)
	}
}
