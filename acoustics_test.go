package acoustics

import "testing"

func TestEnginesCatalogAndAcoustics(t *testing.T) {
	all := Engines()
	if len(all) != 9 {
		t.Fatalf("expected 9 engines, got %d", len(all))
	}

	v8, ok := FindEngine("crossplane-v8")
	if !ok {
		t.Fatal("missing crossplane-v8")
	}
	hz := PrimaryFiringHz(v8, 6000)
	if hz != 400 {
		t.Fatalf("expected 400 Hz primary firing for V8 at 6000 RPM, got %v", hz)
	}

	rotary, ok := FindEngine("wankel-rotary")
	if !ok {
		t.Fatal("missing wankel-rotary")
	}
	if got := PrimaryFiringHz(rotary, 9000); got != 600 {
		t.Fatalf("expected 600 Hz for 4-rotor Wankel at 9000 RPM, got %v", got)
	}

	mph := WheelSpeedMph(v8, 1, 7200)
	if mph < 40 || mph > 45 {
		t.Fatalf("unexpected 1st-gear redline speed: %v MPH", mph)
	}
}
