package meminfo

import (
	"testing"
	"testing/fstest"
)

func cgroup(current, max string) fstest.MapFS {
	return fstest.MapFS{
		"sys/fs/cgroup/memory.current": {Data: []byte(current + "\n")},
		"sys/fs/cgroup/memory.max":     {Data: []byte(max + "\n")},
		"sys/fs/cgroup/memory.stat":    {Data: []byte("anon 488230912\nfile 219385856\nactive_file 18173952\ninactive_file 9252864\n")},
		"proc/meminfo":                 {Data: []byte("MemTotal:       65665488 kB\nMemFree:         1048576 kB\n")},
	}
}

func TestUseLeavesOutTheCacheTheKernelCanDrop(t *testing.T) {
	u, err := Read(cgroup("731344896", "2147483648"))
	if err != nil {
		t.Fatal(err)
	}
	if u.Used != 731344896-9252864 || u.Limit != 2147483648 {
		t.Fatalf("got %+v", u)
	}
}

func TestWithoutALimitTheHostMemoryIsTheLimit(t *testing.T) {
	u, err := Read(cgroup("731344896", "max"))
	if err != nil {
		t.Fatal(err)
	}
	if u.Limit != 65665488*1024 {
		t.Fatalf("limit %d", u.Limit)
	}
}

func TestALimitAboveTheHostIsCappedAtTheHost(t *testing.T) {
	u, err := Read(cgroup("731344896", "9223372036854771712"))
	if err != nil {
		t.Fatal(err)
	}
	if u.Limit != 65665488*1024 {
		t.Fatalf("limit %d", u.Limit)
	}
}

func TestWithoutCgroupV2ThereIsNothingToRead(t *testing.T) {
	if _, err := Read(fstest.MapFS{"proc/meminfo": {Data: []byte("MemTotal: 1024 kB\n")}}); err == nil {
		t.Fatal("expected an error")
	}
}
