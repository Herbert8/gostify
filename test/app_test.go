package test

import (
	"log"
	"os"
	"testing"
)

func setup() {
	log.Println("Before all tests ================>>")
}

func teardown() {
	log.Println("<<================= After all tests")
}

func TestApp(t *testing.T) {
	t.Log("Running tests.")
}

func TestMain(m *testing.M) {
	setup()
	code := m.Run()
	teardown()
	os.Exit(code)
}
