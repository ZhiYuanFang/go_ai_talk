package cachekit

import "testing"

func TestPredictProDisplayKey(t *testing.T) {
	got, err := PredictProDisplayKey(" BabyA ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "voice:predict:prodisplay:babya" {
		t.Fatalf("display key=%s", got)
	}
	pending, err := PredictProImminentPendingKey("BabyA")
	if err != nil {
		t.Fatal(err)
	}
	if pending == got {
		t.Fatal("display key must differ from push pending key")
	}
	basic, err := PredictImminentPendingKey("BabyA")
	if err != nil {
		t.Fatal(err)
	}
	if basic == got {
		t.Fatal("display key must differ from basic pending key")
	}
}
