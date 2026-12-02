package cli

import (
	"flag"
	"reflect"
	"testing"
)

func TestRepeatableFlagsMatchDocker(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	vol, pub, env := new(listFlag), new(listFlag), new(listFlag)
	fs.Var(vol, "volume", "")
	fs.Var(pub, "publish", "")
	fs.Var(env, "env", "")
	args := []string{
		"--volume", "/a:/a:ro", "--volume", "/b:/b",
		"--publish", "80:80", "--publish", "443:443",
		"--env", "A=1", "--env", "B=x,y",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/a:/a:ro", "/b:/b"}; !reflect.DeepEqual(vol.list(), want) {
		t.Fatalf("volume %v want %v", vol.list(), want)
	}
	if want := []string{"80:80", "443:443"}; !reflect.DeepEqual(pub.list(), want) {
		t.Fatalf("publish %v want %v", pub.list(), want)
	}
	if want := []string{"A=1", "B=x,y"}; !reflect.DeepEqual(env.list(), want) {
		t.Fatalf("env %v want %v", env.list(), want)
	}
}
