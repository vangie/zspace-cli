package api

import "testing"

func TestHostPathFor(t *testing.T) {
	cases := map[string]string{
		"/sata1/my/data/docker_vol/books":            "/tmp/zfsv3/sata1/18501646420/data/docker_vol/books",
		"/sata1/my/data":                             "/tmp/zfsv3/sata1/18501646420/data",
		"/tmp/zfsv3/sata1/18501646420/data/a.tar.gz": "/tmp/zfsv3/sata1/18501646420/data/a.tar.gz",
		"/var/run/docker.sock":                       "/var/run/docker.sock",
		"relative/path":                              "relative/path",
	}
	for in, want := range cases {
		if got := HostPathFor("18501646420", in); got != want {
			t.Errorf("%s -> %s, want %s", in, got, want)
		}
	}
	if got := HostPathFor("", "/sata1/my/data"); got != "/sata1/my/data" {
		t.Errorf("no home should keep path, got %s", got)
	}
}
