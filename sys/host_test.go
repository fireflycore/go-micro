package sys

import (
	"encoding/json"
	"testing"
)

// TestHostIdJSON 验证 Go 字段改名后仍可读写原有的宿主机标识。
func TestHostIdJSON(t *testing.T) {
	var info HostInfo
	if err := json.Unmarshal([]byte(`{"host_id":"host-a"}`), &info); err != nil {
		t.Fatal(err)
	}
	if info.HostId != "host-a" {
		t.Fatal("未读取 host_id")
	}
	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["host_id"]) != `"host-a"` {
		t.Fatalf("宿主机标识字段不符 %s", raw)
	}
}
