package store

import "database/sql"

// nullableID binds an optional provenance id (money-circuit, general rate,
// RateOfInterest; #579 R-4a1fcc, R-f00b07) as SQL NULL when it is empty.
func nullableID(id string) any {
	if id == "" {
		return nil
	}
	return id
}

// idOrEmpty is the inverse: a NULL column reads back as the empty id.
func idOrEmpty(n sql.NullString) string {
	if !n.Valid {
		return ""
	}
	return n.String
}
