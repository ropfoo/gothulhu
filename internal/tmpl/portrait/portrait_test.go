package portrait

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/ropfoo/gothulhu/internal/model"
)

func TestPortrait_SameNameSameFace(t *testing.T) {
	c := model.Character{Name: "Peter Shaw", Age: 30, Gender: model.Male}
	if Portrait(c) != Portrait(c) {
		t.Error("the same character should always get the same portrait")
	}
}

func TestPortrait_GreyHair(t *testing.T) {
	young := model.Character{Name: "Mary Shaw", Age: greyAge - 1, Gender: model.Female}
	old := young
	old.Age = greyAge

	if strings.Contains(string(Portrait(young)), grey) {
		t.Error("a young person should not have grey hair")
	}
	if !strings.Contains(string(Portrait(old)), grey) {
		t.Error("an old person should have grey hair")
	}
}

func TestPortrait_AllVariants(t *testing.T) {
	for _, gender := range []model.Gender{model.Male, model.Female} {
		faces := map[string]bool{}
		for i := 0; i < 500; i++ {
			svg := string(Portrait(model.Character{Name: fmt.Sprintf("Name %d", i), Age: 30, Gender: gender}))
			if !faces[svg] {
				checkXML(t, svg)
			}
			faces[svg] = true
		}
		if len(faces) < 40 {
			t.Errorf("%s: only %d different faces", gender, len(faces))
		}
	}
}

func TestPicker(t *testing.T) {
	pick := picker("seed")
	for i := 0; i < 1000; i++ {
		if n := pick(3); n < 0 || n > 2 {
			t.Fatalf("pick(3) = %d", n)
		}
	}
}

func TestGlasses(t *testing.T) {
	if glasses(false) != "" {
		t.Error("nothing should be drawn without glasses")
	}
	if !strings.Contains(glasses(true), "<circle") {
		t.Error("glasses should be drawn")
	}
}

func checkXML(t *testing.T, svg string) {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("invalid svg: %v", err)
		}
	}
}
