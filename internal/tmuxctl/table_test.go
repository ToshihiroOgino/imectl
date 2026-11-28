package tmuxctl

import "testing"

func TestTableOf(t *testing.T) {
	out := "/dev/ttys001\troot\n/dev/ttys004\tprefix\n\n"
	cases := []struct {
		client string
		table  string
		ok     bool
	}{
		{"/dev/ttys001", "root", true},
		{"/dev/ttys004", "prefix", true},
		{"/dev/ttys009", "", false},
	}
	for _, c := range cases {
		table, err := tableOf(out, c.client)
		if table != c.table || (err == nil) != c.ok {
			t.Errorf("tableOf(%q) = %q, %v; want %q, ok %v", c.client, table, err, c.table, c.ok)
		}
	}
}
