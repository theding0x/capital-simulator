package mysql

import (
	driver "github.com/go-sql-driver/mysql"
)

// knownNetworks are the dial networks a capital-simulator DSN may name. A DSN
// that omits the '@' after its credentials parses with the credentials as the
// network (issue #563), so anything else is treated as malformed.
var knownNetworks = map[string]bool{
	"tcp":  true,
	"tcp4": true,
	"tcp6": true,
	"unix": true,
}

// RedactDSN renders dsn as "net(addr)/dbname" for logs, dropping the user,
// password, and query parameters (issue #563). When dsn cannot be parsed, or
// names an unknown network, it returns a fixed placeholder rather than any
// part of the raw string, since the credentials sit at its front.
func RedactDSN(dsn string) string {
	if dsn == "" {
		return "<empty dsn>"
	}
	c, err := driver.ParseDSN(dsn)
	if err != nil || !knownNetworks[c.Net] {
		return "<unparseable dsn>"
	}
	return c.Net + "(" + c.Addr + ")/" + c.DBName
}

// RedactedDSN is RedactDSN applied to c.DSN: the form safe to log.
func (c Config) RedactedDSN() string {
	return RedactDSN(c.DSN)
}
