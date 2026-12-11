package mysql

import (
	"strings"
	"testing"
)

func TestRedactDSN(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		dsn  string
		want string
	}{
		{"default service DSN", "root:capital@tcp(mysql:3306)/commodity?parseTime=true&loc=UTC", "tcp(mysql:3306)/commodity"},
		{"user without password", "reader@tcp(db.internal:3307)/agent", "tcp(db.internal:3307)/agent"},
		{"password with reserved characters", "app:p@ss:w/rd(1)@tcp(10.0.0.5:3306)/market?tls=true", "tcp(10.0.0.5:3306)/market"},
		{"unix socket", "root:capital@unix(/var/run/mysqld/mysqld.sock)/finance", "unix(/var/run/mysqld/mysqld.sock)/finance"},
		{"no schema", "root:capital@tcp(mysql:3306)/", "tcp(mysql:3306)/"},
		{"unparseable", "root:capital@tcp(mysql:3306)", "<unparseable dsn>"},
		{"unknown network", "root:capital(mysql:3306)/commodity", "<unparseable dsn>"},
		{"empty", "", "<empty dsn>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := RedactDSN(tc.dsn)
			if got != tc.want {
				t.Fatalf("RedactDSN(%q) = %q, want %q", tc.dsn, got, tc.want)
			}
		})
	}
}

// The redacted form must never contain the credentials, whatever shape the
// DSN takes (issue #563).
func TestRedactDSN_NeverLeaksCredentials(t *testing.T) {
	t.Parallel()
	const user, pass = "svc_user", "s3cr3t-Pa55"
	dsns := []string{
		user + ":" + pass + "@tcp(mysql:3306)/commodity?parseTime=true",
		user + ":" + pass + "@unix(/tmp/mysql.sock)/agent",
		user + ":" + pass + "@tcp(mysql:3306)",
		user + ":" + pass + "@/simulation",
		user + ":" + pass,
		// No '@': the driver parses the credentials as the network name.
		user + ":" + pass + "(mysql:3306)/commodity",
	}
	for _, dsn := range dsns {
		t.Run(dsn, func(t *testing.T) {
			t.Parallel()
			got := RedactDSN(dsn)
			if strings.Contains(got, pass) || strings.Contains(got, user) {
				t.Errorf("RedactDSN(%q) = %q leaks credentials", dsn, got)
			}
		})
	}
}

func TestConfigValidate_RejectsUnknownNetworkWithoutEchoingDSN(t *testing.T) {
	t.Parallel()
	const pass = "s3cr3t-Pa55"
	cfg := Config{DSN: "svc_user:" + pass + "(mysql:3306)/commodity"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want error for unknown network")
	}
	if strings.Contains(err.Error(), pass) {
		t.Fatalf("Validate() error %q leaks the password", err)
	}
}

func TestConfigValidate_AcceptsServiceDSNs(t *testing.T) {
	t.Parallel()
	for _, dsn := range []string{
		"root:capital@tcp(mysql:3306)/commodity?parseTime=true&loc=UTC",
		"root:capital@unix(/var/run/mysqld/mysqld.sock)/agent",
		"root@/market",
	} {
		t.Run(dsn, func(t *testing.T) {
			t.Parallel()
			if err := (Config{DSN: dsn}).Validate(); err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestConfigRedactedDSN(t *testing.T) {
	t.Parallel()
	cfg := Config{DSN: "root:capital@tcp(mysql:3306)/simulation?parseTime=true&loc=UTC"}
	if got, want := cfg.RedactedDSN(), "tcp(mysql:3306)/simulation"; got != want {
		t.Fatalf("RedactedDSN() = %q, want %q", got, want)
	}
}
