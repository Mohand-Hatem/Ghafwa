package database

import "testing"

func TestConnect_EmptyURL(t *testing.T) {
	db, err := Connect("")
	if err == nil {
		t.Fatal("Connect with an empty URL must return an error")
	}
	if db != nil {
		t.Error("Connect must not return a database when it fails")
	}
}
