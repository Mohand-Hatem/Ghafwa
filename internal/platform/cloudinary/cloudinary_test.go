package cloudinary

import (
	"strings"
	"testing"
)

func TestDeliveryURL(t *testing.T) {
	got := deliveryURL("https://res.cloudinary.com/demo/image/upload/v1/ghafwa/a.jpg")
	want := "https://res.cloudinary.com/demo/image/upload/f_auto,q_auto/v1/ghafwa/a.jpg"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestNewRejectsBadURLsWithoutRepeatingThem(t *testing.T) {
	for _, url := range []string{"", "cloudinary://only-key@cloud", "https://k:hidden@cloud", "cloudinary://k:hidden@%zz"} {
		if _, err := New(url); err == nil {
			t.Errorf("%q was accepted", url)
		} else if strings.Contains(err.Error(), "hidden") {
			t.Errorf("the error repeats the secret: %v", err)
		}
	}
}
