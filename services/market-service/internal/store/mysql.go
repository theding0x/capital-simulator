package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	pkgmysql "github.com/theding0x/capital-simulator/pkg/mysql"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

//go:embed migrations
var migrationsFS embed.FS

const (
	keyUniversalEquivalent = "universal_equivalent"
	keyMoneyCommodity      = "money_commodity"
)

// MySQL is a MySQL-backed Store for market-service. Construct via NewMySQL.
type MySQL struct {
	db  *sql.DB
	now func() time.Time
}

// NewMySQL returns a Store backed by db and runs any pending migrations.
func NewMySQL(ctx context.Context, db *sql.DB) (*MySQL, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	if err := pkgmysql.Migrate(ctx, db, sub); err != nil {
		return nil, err
	}
	return &MySQL{db: db, now: time.Now}, nil
}

// --- Owner ------------------------------------------------------------------

func (m *MySQL) CreateOwner(ctx context.Context, o market.Owner) (market.Owner, error) {
	if err := o.Validate(); err != nil {
		return market.Owner{}, err
	}
	if o.ID.IsZero() {
		o.ID = market.NewOwnerID()
	}
	now := m.now().UTC()
	o.CreatedAt = now
	o.UpdatedAt = now
	const q = `INSERT INTO owners (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`
	_, err := m.db.ExecContext(ctx, q, string(o.ID), o.Name, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		if isDuplicate(err) {
			return market.Owner{}, ErrAlreadyExists
		}
		return market.Owner{}, err
	}
	return o, nil
}

func (m *MySQL) GetOwner(ctx context.Context, id market.OwnerID) (market.Owner, error) {
	const q = `SELECT id, name, created_at, updated_at FROM owners WHERE id = ?`
	var o market.Owner
	var rawID string
	err := m.db.QueryRowContext(ctx, q, string(id)).Scan(&rawID, &o.Name, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market.Owner{}, ErrNotFound
	}
	if err != nil {
		return market.Owner{}, err
	}
	o.ID = market.OwnerID(rawID)
	return o, nil
}

func (m *MySQL) ListOwners(ctx context.Context) ([]market.Owner, error) {
	const q = `SELECT id, name, created_at, updated_at FROM owners ORDER BY created_at ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []market.Owner
	for rows.Next() {
		var o market.Owner
		var rawID string
		if err := rows.Scan(&rawID, &o.Name, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		o.ID = market.OwnerID(rawID)
		out = append(out, o)
	}
	return out, rows.Err()
}

// --- Offer ------------------------------------------------------------------

func (m *MySQL) CreateOffer(ctx context.Context, o market.Offer) (market.Offer, error) {
	if err := o.Validate(); err != nil {
		return market.Offer{}, err
	}
	if o.ID.IsZero() {
		o.ID = market.NewOfferID()
	}
	o.CreatedAt = m.now().UTC()
	const q = `INSERT INTO offers
		(id, owner_id, commodity_id, quantity, seeks_kind, seeks_commodity_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := m.db.ExecContext(ctx, q,
		string(o.ID), string(o.OwnerID), string(o.CommodityID),
		o.Quantity, o.SeeksKind, string(o.SeeksCommodityID), o.CreatedAt,
	)
	if err != nil {
		if isDuplicate(err) {
			return market.Offer{}, ErrAlreadyExists
		}
		return market.Offer{}, err
	}
	return o, nil
}

func (m *MySQL) GetOffer(ctx context.Context, id market.OfferID) (market.Offer, error) {
	const q = `SELECT id, owner_id, commodity_id, quantity, seeks_kind, seeks_commodity_id, created_at
		FROM offers WHERE id = ?`
	return scanOffer(m.db.QueryRowContext(ctx, q, string(id)))
}

func (m *MySQL) ListOffers(ctx context.Context) ([]market.Offer, error) {
	const q = `SELECT id, owner_id, commodity_id, quantity, seeks_kind, seeks_commodity_id, created_at
		FROM offers ORDER BY created_at ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []market.Offer
	for rows.Next() {
		var o market.Offer
		var id, ownerID, commodityID, seeksCommodityID string
		if err := rows.Scan(&id, &ownerID, &commodityID, &o.Quantity,
			&o.SeeksKind, &seeksCommodityID, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.ID = market.OfferID(id)
		o.OwnerID = market.OwnerID(ownerID)
		o.CommodityID = market.CommodityID(commodityID)
		o.SeeksCommodityID = market.CommodityID(seeksCommodityID)
		out = append(out, o)
	}
	return out, rows.Err()
}

func (m *MySQL) DeleteOffer(ctx context.Context, id market.OfferID) error {
	res, err := m.db.ExecContext(ctx, `DELETE FROM offers WHERE id = ?`, string(id))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete offer: rows affected: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func scanOffer(row *sql.Row) (market.Offer, error) {
	var o market.Offer
	var id, ownerID, commodityID, seeksCommodityID string
	err := row.Scan(&id, &ownerID, &commodityID, &o.Quantity,
		&o.SeeksKind, &seeksCommodityID, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market.Offer{}, ErrNotFound
	}
	if err != nil {
		return market.Offer{}, err
	}
	o.ID = market.OfferID(id)
	o.OwnerID = market.OwnerID(ownerID)
	o.CommodityID = market.CommodityID(commodityID)
	o.SeeksCommodityID = market.CommodityID(seeksCommodityID)
	return o, nil
}

// --- Exchange ---------------------------------------------------------------

func (m *MySQL) CreateExchange(ctx context.Context, e market.Exchange) (market.Exchange, error) {
	if err := e.Validate(); err != nil {
		return market.Exchange{}, err
	}
	if e.ID.IsZero() {
		e.ID = market.NewExchangeID()
	}
	e.CreatedAt = m.now().UTC()
	const q = `INSERT INTO exchanges
		(id, giver_id, receiver_id, giver_commodity_id, giver_qty, receiver_commodity_id, receiver_qty, realised_value, created_at, giver_transport_leg_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''))`
	_, err := m.db.ExecContext(ctx, q,
		string(e.ID),
		string(e.GiverID), string(e.ReceiverID),
		string(e.GiverCommodityID), e.GiverQty,
		string(e.ReceiverCommodityID), e.ReceiverQty,
		int64(e.RealisedValue), e.CreatedAt, e.GiverTransportLegID,
	)
	if err != nil {
		if isDuplicate(err) {
			return market.Exchange{}, ErrAlreadyExists
		}
		return market.Exchange{}, err
	}
	return e, nil
}

func (m *MySQL) GetExchange(ctx context.Context, id market.ExchangeID) (market.Exchange, error) {
	const q = `SELECT id, giver_id, receiver_id, giver_commodity_id, giver_qty,
		receiver_commodity_id, receiver_qty, realised_value, created_at, COALESCE(giver_transport_leg_id, '')
		FROM exchanges WHERE id = ?`
	return scanExchange(m.db.QueryRowContext(ctx, q, string(id)))
}

// MarkExchangeSettled records that both circuit legs of the exchange are closed.
func (m *MySQL) MarkExchangeSettled(ctx context.Context, id market.ExchangeID) error {
	_, err := m.db.ExecContext(ctx, `UPDATE exchanges SET settled_at = ? WHERE id = ? AND settled_at IS NULL`,
		m.now().UTC(), string(id))
	return err
}

// RecordSettlementFailure counts a failed send, which puts the exchange behind
// those tried fewer times.
func (m *MySQL) RecordSettlementFailure(ctx context.Context, id market.ExchangeID) error {
	_, err := m.db.ExecContext(ctx, `UPDATE exchanges SET settle_attempts = settle_attempts + 1 WHERE id = ?`, string(id))
	return err
}

// ListUnsettledExchanges returns up to limit exchanges whose circuit legs are
// not yet closed, the least tried first and then the oldest.
func (m *MySQL) ListUnsettledExchanges(ctx context.Context, limit int) ([]market.Exchange, error) {
	const q = `SELECT id, giver_id, receiver_id, giver_commodity_id, giver_qty,
		receiver_commodity_id, receiver_qty, realised_value, created_at, COALESCE(giver_transport_leg_id, '')
		FROM exchanges WHERE settled_at IS NULL AND settle_attempts < ?
		ORDER BY settle_attempts ASC, created_at ASC LIMIT ?`
	rows, err := m.db.QueryContext(ctx, q, MaxSettlementAttempts, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []market.Exchange{}
	for rows.Next() {
		e, err := scanExchangeRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (m *MySQL) ListExchanges(ctx context.Context) ([]market.Exchange, error) {
	const q = `SELECT id, giver_id, receiver_id, giver_commodity_id, giver_qty,
		receiver_commodity_id, receiver_qty, realised_value, created_at, COALESCE(giver_transport_leg_id, '')
		FROM exchanges ORDER BY created_at ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []market.Exchange
	for rows.Next() {
		e, err := scanExchangeRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func scanExchange(row *sql.Row) (market.Exchange, error) {
	var e market.Exchange
	var id, giverID, receiverID, giverCID, receiverCID string
	var rv int64
	err := row.Scan(&id, &giverID, &receiverID, &giverCID, &e.GiverQty,
		&receiverCID, &e.ReceiverQty, &rv, &e.CreatedAt, &e.GiverTransportLegID)
	if errors.Is(err, sql.ErrNoRows) {
		return market.Exchange{}, ErrNotFound
	}
	if err != nil {
		return market.Exchange{}, err
	}
	e.ID = market.ExchangeID(id)
	e.GiverID = market.OwnerID(giverID)
	e.ReceiverID = market.OwnerID(receiverID)
	e.GiverCommodityID = market.CommodityID(giverCID)
	e.ReceiverCommodityID = market.CommodityID(receiverCID)
	e.RealisedValue = market.RealisedValue(rv)
	return e, nil
}

func scanExchangeRow(rows *sql.Rows) (market.Exchange, error) {
	var e market.Exchange
	var id, giverID, receiverID, giverCID, receiverCID string
	var rv int64
	if err := rows.Scan(&id, &giverID, &receiverID, &giverCID, &e.GiverQty,
		&receiverCID, &e.ReceiverQty, &rv, &e.CreatedAt, &e.GiverTransportLegID); err != nil {
		return market.Exchange{}, err
	}
	e.ID = market.ExchangeID(id)
	e.GiverID = market.OwnerID(giverID)
	e.ReceiverID = market.OwnerID(receiverID)
	e.GiverCommodityID = market.CommodityID(giverCID)
	e.ReceiverCommodityID = market.CommodityID(receiverCID)
	e.RealisedValue = market.RealisedValue(rv)
	return e, nil
}

// --- UniversalEquivalent (singleton in market_config) -----------------------

func (m *MySQL) SetUniversalEquivalent(ctx context.Context, ue market.UniversalEquivalent) (market.UniversalEquivalent, error) {
	existing, err := m.GetUniversalEquivalent(ctx)
	if err == nil && existing.CommodityID == ue.CommodityID {
		return existing, nil
	}
	if ue.SetAt.IsZero() {
		ue.SetAt = m.now().UTC()
	}
	const q = `INSERT INTO market_config (key_name, commodity_id, ts) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE commodity_id = VALUES(commodity_id), ts = VALUES(ts)`
	_, err = m.db.ExecContext(ctx, q, keyUniversalEquivalent, string(ue.CommodityID), ue.SetAt)
	if err != nil {
		return market.UniversalEquivalent{}, err
	}
	return ue, nil
}

func (m *MySQL) GetUniversalEquivalent(ctx context.Context) (market.UniversalEquivalent, error) {
	const q = `SELECT commodity_id, ts FROM market_config WHERE key_name = ?`
	var commodityID string
	var ue market.UniversalEquivalent
	err := m.db.QueryRowContext(ctx, q, keyUniversalEquivalent).Scan(&commodityID, &ue.SetAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market.UniversalEquivalent{}, ErrNotFound
	}
	if err != nil {
		return market.UniversalEquivalent{}, err
	}
	ue.CommodityID = market.CommodityID(commodityID)
	return ue, nil
}

// --- MoneyCommodity (singleton in market_config) ----------------------------

func (m *MySQL) SetMoneyCommodity(ctx context.Context, mc market.MoneyCommodity) (market.MoneyCommodity, error) {
	// Idempotent: money that has already crystallised keeps its CreatedAt.
	existing, err := m.GetMoneyCommodity(ctx)
	if err == nil && existing.CommodityID == mc.CommodityID {
		return existing, nil
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return market.MoneyCommodity{}, err
	}
	if mc.CreatedAt.IsZero() {
		mc.CreatedAt = m.now().UTC()
	}
	const q = `INSERT INTO market_config (key_name, commodity_id, ts) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE commodity_id = VALUES(commodity_id), ts = VALUES(ts)`
	_, err = m.db.ExecContext(ctx, q, keyMoneyCommodity, string(mc.CommodityID), mc.CreatedAt)
	if err != nil {
		return market.MoneyCommodity{}, err
	}
	return mc, nil
}

func (m *MySQL) GetMoneyCommodity(ctx context.Context) (market.MoneyCommodity, error) {
	const q = `SELECT commodity_id, ts FROM market_config WHERE key_name = ?`
	var commodityID string
	var mc market.MoneyCommodity
	err := m.db.QueryRowContext(ctx, q, keyMoneyCommodity).Scan(&commodityID, &mc.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market.MoneyCommodity{}, ErrNotFound
	}
	if err != nil {
		return market.MoneyCommodity{}, err
	}
	mc.CommodityID = market.CommodityID(commodityID)
	return mc, nil
}

// --- Price ------------------------------------------------------------------

func (m *MySQL) SetPrice(ctx context.Context, p market.Price) (market.Price, error) {
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = m.now().UTC()
	}
	const q = `INSERT INTO prices (commodity_id, money_commodity_id, amount, updated_at) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE money_commodity_id = VALUES(money_commodity_id),
		amount = VALUES(amount), updated_at = VALUES(updated_at)`
	_, err := m.db.ExecContext(ctx, q,
		string(p.CommodityID), string(p.MoneyCommodityID), int64(p.Amount), p.UpdatedAt)
	if err != nil {
		return market.Price{}, err
	}
	return p, nil
}

func (m *MySQL) GetPrice(ctx context.Context, commodityID market.CommodityID) (market.Price, error) {
	const q = `SELECT commodity_id, money_commodity_id, amount, updated_at FROM prices WHERE commodity_id = ?`
	var p market.Price
	var cid, mcid string
	var amount int64
	err := m.db.QueryRowContext(ctx, q, string(commodityID)).Scan(&cid, &mcid, &amount, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market.Price{}, ErrNotFound
	}
	if err != nil {
		return market.Price{}, err
	}
	p.CommodityID = market.CommodityID(cid)
	p.MoneyCommodityID = market.CommodityID(mcid)
	p.Amount = market.PriceAmount(amount)
	return p, nil
}

func (m *MySQL) ListPrices(ctx context.Context) ([]market.Price, error) {
	const q = `SELECT commodity_id, money_commodity_id, amount, updated_at FROM prices ORDER BY commodity_id ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []market.Price
	for rows.Next() {
		var p market.Price
		var cid, mcid string
		var amount int64
		if err := rows.Scan(&cid, &mcid, &amount, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.CommodityID = market.CommodityID(cid)
		p.MoneyCommodityID = market.CommodityID(mcid)
		p.Amount = market.PriceAmount(amount)
		out = append(out, p)
	}
	return out, rows.Err()
}

// --- Vol. II Ch. 5 — TurnoverTimeStore -------------------------------------

func (m *MySQL) CreateTurnoverTime(ctx context.Context, t circulation.TurnoverTime) (circulation.TurnoverTime, error) {
	if err := t.Validate(); err != nil {
		return circulation.TurnoverTime{}, err
	}
	if t.ID.IsZero() {
		t.ID = circulation.NewTurnoverTimeID()
	}
	now := m.now()
	t.CreatedAt = now
	t.UpdatedAt = now
	const q = `INSERT INTO turnover_times
		(id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos, latent_nanos,
		 natural_process_nanos, selling_time_nanos, buying_time_nanos, circulation_open, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`
	_, err := m.db.ExecContext(ctx, q,
		string(t.ID), string(t.IndustrialCapitalID),
		t.Production.LabourTimeNanos, t.Production.LabourInterruptionNanos,
		t.Production.LatentNanos, t.Production.NaturalProcessNanos,
		t.Circulation.SellingTimeNanos, t.Circulation.BuyingTimeNanos,
		t.CirculationOpen, t.CreatedAt, t.UpdatedAt)
	if err != nil {
		if isDuplicate(err) {
			return circulation.TurnoverTime{}, ErrAlreadyExists
		}
		return circulation.TurnoverTime{}, err
	}
	return t, nil
}

func (m *MySQL) GetTurnoverTime(ctx context.Context, id circulation.TurnoverTimeID) (circulation.TurnoverTime, error) {
	const q = `SELECT id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos,
		latent_nanos, natural_process_nanos, selling_time_nanos, buying_time_nanos,
		circulation_open, created_at, updated_at FROM turnover_times WHERE id = ?`
	row := m.db.QueryRowContext(ctx, q, string(id))
	return scanTurnoverTime(row)
}

func scanTurnoverTime(row *sql.Row) (circulation.TurnoverTime, error) {
	var t circulation.TurnoverTime
	var tid, capID string
	err := row.Scan(&tid, &capID,
		&t.Production.LabourTimeNanos, &t.Production.LabourInterruptionNanos,
		&t.Production.LatentNanos, &t.Production.NaturalProcessNanos,
		&t.Circulation.SellingTimeNanos, &t.Circulation.BuyingTimeNanos,
		&t.CirculationOpen, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.TurnoverTime{}, ErrNotFound
	}
	if err != nil {
		return circulation.TurnoverTime{}, err
	}
	t.ID = circulation.TurnoverTimeID(tid)
	t.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	return t, nil
}

func (m *MySQL) ListTurnoverTimes(ctx context.Context) ([]circulation.TurnoverTime, error) {
	const q = `SELECT id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos,
		latent_nanos, natural_process_nanos, selling_time_nanos, buying_time_nanos,
		circulation_open, created_at, updated_at FROM turnover_times ORDER BY created_at ASC`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []circulation.TurnoverTime
	for rows.Next() {
		var t circulation.TurnoverTime
		var tid, capID string
		if err := rows.Scan(&tid, &capID,
			&t.Production.LabourTimeNanos, &t.Production.LabourInterruptionNanos,
			&t.Production.LatentNanos, &t.Production.NaturalProcessNanos,
			&t.Circulation.SellingTimeNanos, &t.Circulation.BuyingTimeNanos,
			&t.CirculationOpen, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.ID = circulation.TurnoverTimeID(tid)
		t.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (m *MySQL) AddLabourTime(ctx context.Context, id circulation.TurnoverTimeID, nanos int64) (circulation.TurnoverTime, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.TurnoverTime{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockTurnoverForProduction(ctx, tx, id); err != nil {
		return circulation.TurnoverTime{}, err
	}
	const q = `UPDATE turnover_times SET labour_time_nanos = labour_time_nanos + ?, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, q, nanos, m.now(), string(id)); err != nil {
		return circulation.TurnoverTime{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.TurnoverTime{}, err
	}
	return m.GetTurnoverTime(ctx, id)
}

func (m *MySQL) AddLabourInterruption(ctx context.Context, id circulation.TurnoverTimeID, nanos int64) (circulation.TurnoverTime, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.TurnoverTime{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockTurnoverForProduction(ctx, tx, id); err != nil {
		return circulation.TurnoverTime{}, err
	}
	const q = `UPDATE turnover_times SET labour_interruption_nanos = labour_interruption_nanos + ?, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, q, nanos, m.now(), string(id)); err != nil {
		return circulation.TurnoverTime{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.TurnoverTime{}, err
	}
	return m.GetTurnoverTime(ctx, id)
}

// lockTurnoverForProduction locks the turnover_times row inside tx and
// refuses a production sub-span while circulation is open (the spec's
// mutual-exclusion invariant).
func lockTurnoverForProduction(ctx context.Context, tx *sql.Tx, id circulation.TurnoverTimeID) error {
	const q = `SELECT circulation_open FROM turnover_times WHERE id = ? FOR UPDATE`
	var open bool
	if err := tx.QueryRowContext(ctx, q, string(id)).Scan(&open); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if open {
		return circulation.ErrConcurrentProductionAndCirculation
	}
	return nil
}

func (m *MySQL) RecordLatentMP(ctx context.Context, lpc circulation.LatentProductiveCapital) (circulation.LatentProductiveCapital, error) {
	if err := lpc.Validate(); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	if lpc.ID.IsZero() {
		lpc.ID = circulation.NewLatentProductiveCapitalID()
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockTurnoverForProduction(ctx, tx, lpc.TurnoverTimeID); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	const q = `INSERT INTO latent_productive_capital
		(id, turnover_time_id, industrial_capital_id, pence, held_at, entered_production_at)
		VALUES (?,?,?,?,?,?)`
	if _, err := tx.ExecContext(ctx, q,
		string(lpc.ID), string(lpc.TurnoverTimeID), string(lpc.IndustrialCapitalID),
		int64(lpc.Pence), lpc.HeldAt, lpc.EnteredProductionAt); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	// Only a closed span adds latent time (#526, R-930b05).
	const upd = `UPDATE turnover_times SET latent_nanos = latent_nanos + ?, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, upd, lpc.LatentNanos(), m.now(), string(lpc.TurnoverTimeID)); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	return lpc, nil
}

func (m *MySQL) EnterLatentProduction(ctx context.Context, id circulation.TurnoverTimeID, lpcID circulation.LatentProductiveCapitalID, at time.Time) (circulation.LatentProductiveCapital, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockTurnoverForProduction(ctx, tx, id); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	const sel = `SELECT industrial_capital_id, pence, held_at, entered_production_at
		FROM latent_productive_capital WHERE id = ? AND turnover_time_id = ? FOR UPDATE`
	lpc := circulation.LatentProductiveCapital{ID: lpcID, TurnoverTimeID: id}
	var capID string
	var pence int64
	var entered sql.NullTime
	err = tx.QueryRowContext(ctx, sel, string(lpcID), string(id)).Scan(&capID, &pence, &lpc.HeldAt, &entered)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.LatentProductiveCapital{}, ErrNotFound
	} else if err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	if entered.Valid {
		return circulation.LatentProductiveCapital{}, circulation.ErrLatentAlreadyEntered
	}
	lpc.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	lpc.Pence = circulation.Pence(pence)
	at = at.UTC()
	lpc.EnteredProductionAt = &at
	if err := lpc.Validate(); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	const updL = `UPDATE latent_productive_capital SET entered_production_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, updL, at, string(lpcID)); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	const updT = `UPDATE turnover_times SET latent_nanos = latent_nanos + ?, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, updT, lpc.LatentNanos(), m.now(), string(id)); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.LatentProductiveCapital{}, err
	}
	return lpc, nil
}

func (m *MySQL) RecordNaturalProcess(ctx context.Context, nps circulation.NaturalProcessSpan) (circulation.NaturalProcessSpan, error) {
	if err := nps.Validate(); err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	if nps.ID.IsZero() {
		nps.ID = circulation.NewNaturalProcessSpanID()
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockTurnoverForProduction(ctx, tx, nps.TurnoverTimeID); err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	const q = `INSERT INTO natural_process_spans
		(id, turnover_time_id, industrial_capital_id, process, duration_nanos, started_at)
		VALUES (?,?,?,?,?,?)`
	if _, err := tx.ExecContext(ctx, q,
		string(nps.ID), string(nps.TurnoverTimeID), string(nps.IndustrialCapitalID),
		string(nps.Process), nps.DurationNanos, nps.StartedAt); err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	const upd = `UPDATE turnover_times SET natural_process_nanos = natural_process_nanos + ?, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, upd, nps.DurationNanos, m.now(), string(nps.TurnoverTimeID)); err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.NaturalProcessSpan{}, err
	}
	return nps, nil
}

func (m *MySQL) OpenSellingPhase(ctx context.Context, sp circulation.SellingPhase) (circulation.SellingPhase, error) {
	if sp.ID.IsZero() {
		sp.ID = circulation.NewSellingPhaseID()
	}
	if sp.Outcome == "" {
		sp.Outcome = circulation.OutcomePending
	}
	const q = `INSERT INTO selling_phases
		(id, turnover_time_id, industrial_capital_id, commodity_circuit_id,
		 commodity_id, commodity_value_pence, opened_at, outcome)
		VALUES (?,?,?,?,?,?,?,?)`
	_, err := m.db.ExecContext(ctx, q,
		string(sp.ID), string(sp.TurnoverTimeID), string(sp.IndustrialCapitalID),
		string(sp.CommodityCircuitID), string(sp.CommodityID), int64(sp.CommodityValuePence),
		sp.OpenedAt, string(sp.Outcome))
	if err != nil {
		if isDuplicate(err) {
			return circulation.SellingPhase{}, circulation.ErrSellingPhaseAlreadyOpen
		}
		return circulation.SellingPhase{}, err
	}
	const upd = `UPDATE turnover_times SET circulation_open = true, updated_at = ? WHERE id = ?`
	if _, err := m.db.ExecContext(ctx, upd, m.now(), string(sp.TurnoverTimeID)); err != nil {
		return circulation.SellingPhase{}, err
	}
	return sp, nil
}

func (m *MySQL) CloseSellingPhase(ctx context.Context, id circulation.TurnoverTimeID, spID circulation.SellingPhaseID, outcome circulation.SellingOutcome) (circulation.SellingPhase, error) {
	now := m.now()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.SellingPhase{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock the open phase so the perishability check and the close are one act.
	const sel = `SELECT id, turnover_time_id, industrial_capital_id, commodity_circuit_id,
		commodity_id, commodity_value_pence, opened_at, outcome
		FROM selling_phases
		WHERE id = ? AND turnover_time_id = ? AND closed_at IS NULL
		FOR UPDATE`
	var sp circulation.SellingPhase
	var sid, ttid, capID, ccid, cid, oc string
	var valuePence int64
	err = tx.QueryRowContext(ctx, sel, string(spID), string(id)).
		Scan(&sid, &ttid, &capID, &ccid, &cid, &valuePence, &sp.OpenedAt, &oc)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.SellingPhase{}, circulation.ErrNoOpenSellingPhase
	} else if err != nil {
		return circulation.SellingPhase{}, err
	}
	sp.ID = circulation.SellingPhaseID(sid)
	sp.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
	sp.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	sp.CommodityCircuitID = circulation.CommodityCircuitID(ccid)
	sp.CommodityID = circulation.CommodityID(cid)
	sp.CommodityValuePence = circulation.Pence(valuePence)
	sp.Outcome = circulation.SellingOutcome(oc)

	// A missing Perishability row is the zero value: no limit.
	var p circulation.Perishability
	if sp.CommodityID != "" {
		const pq = `SELECT id, commodity_id, window_nanos FROM perishability WHERE commodity_id = ?`
		var pid, pcid string
		err := tx.QueryRowContext(ctx, pq, string(sp.CommodityID)).Scan(&pid, &pcid, &p.WindowNanos)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return circulation.SellingPhase{}, err
		}
		p.ID = circulation.PerishabilityID(pid)
		p.CommodityID = circulation.CommodityID(pcid)
	}

	sp, loss := circulation.CloseSelling(sp, now, outcome, p)

	const upq = `UPDATE selling_phases SET closed_at = ?, outcome = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, upq, now, string(sp.Outcome), string(sp.ID)); err != nil {
		return circulation.SellingPhase{}, err
	}
	if loss != nil {
		loss.ID = circulation.NewValueLossID()
		const ins = `INSERT INTO value_losses
			(id, selling_phase_id, turnover_time_id, industrial_capital_id, commodity_id,
			 value_lost_pence, surplus_realised_pence, elapsed_nanos, window_nanos, forced, recorded_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`
		if _, err := tx.ExecContext(ctx, ins,
			string(loss.ID), string(loss.SellingPhaseID), string(loss.TurnoverTimeID),
			string(loss.IndustrialCapitalID), string(loss.CommodityID),
			int64(loss.ValueLostPence), int64(loss.SurplusRealisedPence),
			loss.ElapsedNanos, loss.WindowNanos, loss.Forced, loss.RecordedAt); err != nil {
			return circulation.SellingPhase{}, err
		}
	}
	const upd = `UPDATE turnover_times SET selling_time_nanos = selling_time_nanos + TIMESTAMPDIFF(second, ?, ?) * 1000000000, updated_at = ? WHERE id = ?`
	if _, err := tx.ExecContext(ctx, upd, sp.OpenedAt, now, now, string(id)); err != nil {
		return circulation.SellingPhase{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.SellingPhase{}, err
	}
	return sp, nil
}

func (m *MySQL) ListValueLosses(ctx context.Context, id circulation.TurnoverTimeID) ([]circulation.ValueLoss, error) {
	var exists int
	if err := m.db.QueryRowContext(ctx, `SELECT 1 FROM turnover_times WHERE id = ?`, string(id)).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	const q = `SELECT id, selling_phase_id, turnover_time_id, industrial_capital_id, commodity_id,
		value_lost_pence, surplus_realised_pence, elapsed_nanos, window_nanos, forced, recorded_at
		FROM value_losses WHERE turnover_time_id = ? ORDER BY recorded_at, id`
	rows, err := m.db.QueryContext(ctx, q, string(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]circulation.ValueLoss, 0)
	for rows.Next() {
		var l circulation.ValueLoss
		var lid, spid, ttid, capID, cid string
		var lost, surplus int64
		if err := rows.Scan(&lid, &spid, &ttid, &capID, &cid, &lost, &surplus,
			&l.ElapsedNanos, &l.WindowNanos, &l.Forced, &l.RecordedAt); err != nil {
			return nil, err
		}
		l.ID = circulation.ValueLossID(lid)
		l.SellingPhaseID = circulation.SellingPhaseID(spid)
		l.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
		l.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
		l.CommodityID = circulation.CommodityID(cid)
		l.ValueLostPence = circulation.Pence(lost)
		l.SurplusRealisedPence = circulation.Pence(surplus)
		out = append(out, l)
	}
	return out, rows.Err()
}

// ListValueLossesByCommodityCircuit returns the value-losses of every selling
// phase that sold the C′ of commodity circuit cc (#564).
func (m *MySQL) ListValueLossesByCommodityCircuit(ctx context.Context, cc circulation.CommodityCircuitID) ([]circulation.ValueLoss, error) {
	const q = `SELECT vl.id, vl.selling_phase_id, vl.turnover_time_id, vl.industrial_capital_id, vl.commodity_id,
		vl.value_lost_pence, vl.surplus_realised_pence, vl.elapsed_nanos, vl.window_nanos, vl.forced, vl.recorded_at
		FROM value_losses vl JOIN selling_phases sp ON sp.id = vl.selling_phase_id
		WHERE sp.commodity_circuit_id = ? ORDER BY vl.recorded_at, vl.id`
	rows, err := m.db.QueryContext(ctx, q, string(cc))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]circulation.ValueLoss, 0)
	for rows.Next() {
		var l circulation.ValueLoss
		var lid, spid, ttid, capID, cid string
		var lost, surplus int64
		if err := rows.Scan(&lid, &spid, &ttid, &capID, &cid, &lost, &surplus,
			&l.ElapsedNanos, &l.WindowNanos, &l.Forced, &l.RecordedAt); err != nil {
			return nil, err
		}
		l.ID = circulation.ValueLossID(lid)
		l.SellingPhaseID = circulation.SellingPhaseID(spid)
		l.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
		l.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
		l.CommodityID = circulation.CommodityID(cid)
		l.ValueLostPence = circulation.Pence(lost)
		l.SurplusRealisedPence = circulation.Pence(surplus)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (m *MySQL) OpenBuyingPhase(ctx context.Context, bp circulation.BuyingPhase) (circulation.BuyingPhase, error) {
	if bp.ID.IsZero() {
		bp.ID = circulation.NewBuyingPhaseID()
	}
	const q = `INSERT INTO buying_phases
		(id, turnover_time_id, industrial_capital_id, money_circuit_id, opened_at, market_location)
		VALUES (?,?,?,?,?,?)`
	_, err := m.db.ExecContext(ctx, q,
		string(bp.ID), string(bp.TurnoverTimeID), string(bp.IndustrialCapitalID),
		string(bp.MoneyCircuitID), bp.OpenedAt, bp.MarketLocation)
	if err != nil {
		if isDuplicate(err) {
			return circulation.BuyingPhase{}, circulation.ErrBuyingPhaseAlreadyOpen
		}
		return circulation.BuyingPhase{}, err
	}
	const upd = `UPDATE turnover_times SET circulation_open = true, updated_at = ? WHERE id = ?`
	if _, err := m.db.ExecContext(ctx, upd, m.now(), string(bp.TurnoverTimeID)); err != nil {
		return circulation.BuyingPhase{}, err
	}
	return bp, nil
}

func (m *MySQL) CloseBuyingPhase(ctx context.Context, id circulation.TurnoverTimeID, bpID circulation.BuyingPhaseID) (circulation.BuyingPhase, error) {
	now := m.now()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.BuyingPhase{}, err
	}
	defer func() { _ = tx.Rollback() }()
	const q = `UPDATE buying_phases SET closed_at = ? WHERE id = ? AND turnover_time_id = ? AND closed_at IS NULL`
	res, err := tx.ExecContext(ctx, q, now, string(bpID), string(id))
	if err != nil {
		return circulation.BuyingPhase{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return circulation.BuyingPhase{}, circulation.ErrNoOpenBuyingPhase
	}
	const sel = `SELECT id, turnover_time_id, industrial_capital_id, money_circuit_id, opened_at, closed_at, market_location FROM buying_phases WHERE id = ?`
	row := tx.QueryRowContext(ctx, sel, string(bpID))
	var bp circulation.BuyingPhase
	var bid, ttid, capID, mcid string
	if err := row.Scan(&bid, &ttid, &capID, &mcid, &bp.OpenedAt, &bp.ClosedAt, &bp.MarketLocation); err != nil {
		return circulation.BuyingPhase{}, err
	}
	bp.ID = circulation.BuyingPhaseID(bid)
	bp.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
	bp.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	bp.MoneyCircuitID = circulation.MoneyCircuitID(mcid)

	// Circulation stays open while a selling phase is still open, as in
	// Memory.CloseBuyingPhase (#526, R-930b05).
	const upd = `UPDATE turnover_times
		SET buying_time_nanos = buying_time_nanos + TIMESTAMPDIFF(second, ?, ?) * 1000000000,
		    circulation_open = EXISTS(SELECT 1 FROM selling_phases WHERE turnover_time_id = ? AND closed_at IS NULL),
		    updated_at = ?
		WHERE id = ?`
	if _, err := tx.ExecContext(ctx, upd, bp.OpenedAt, now, string(id), now, string(id)); err != nil {
		return circulation.BuyingPhase{}, err
	}
	if err := tx.Commit(); err != nil {
		return circulation.BuyingPhase{}, err
	}
	return bp, nil
}

func (m *MySQL) SetPerishability(ctx context.Context, p circulation.Perishability) (circulation.Perishability, error) {
	if p.ID.IsZero() {
		p.ID = circulation.NewPerishabilityID()
	}
	const q = `INSERT INTO perishability (id, commodity_id, window_nanos)
		VALUES (?,?,?) ON DUPLICATE KEY UPDATE window_nanos = VALUES(window_nanos)`
	if _, err := m.db.ExecContext(ctx, q, string(p.ID), string(p.CommodityID), p.WindowNanos); err != nil {
		return circulation.Perishability{}, err
	}
	return p, nil
}

func (m *MySQL) GetPerishability(ctx context.Context, commodityID circulation.CommodityID) (circulation.Perishability, error) {
	const q = `SELECT id, commodity_id, window_nanos FROM perishability WHERE commodity_id = ?`
	row := m.db.QueryRowContext(ctx, q, string(commodityID))
	var p circulation.Perishability
	var pid, cid string
	if err := row.Scan(&pid, &cid, &p.WindowNanos); errors.Is(err, sql.ErrNoRows) {
		return circulation.Perishability{}, ErrNotFound
	} else if err != nil {
		return circulation.Perishability{}, err
	}
	p.ID = circulation.PerishabilityID(pid)
	p.CommodityID = circulation.CommodityID(cid)
	return p, nil
}

func (m *MySQL) SetMarketSeparation(ctx context.Context, ms circulation.MarketSeparation) (circulation.MarketSeparation, error) {
	if ms.ID.IsZero() {
		ms.ID = circulation.NewMarketSeparationID()
	}
	const q = `INSERT INTO market_separation
		(id, industrial_capital_id, selling_market_id, buying_market_id)
		VALUES (?,?,?,?) ON DUPLICATE KEY UPDATE selling_market_id = VALUES(selling_market_id), buying_market_id = VALUES(buying_market_id)`
	if _, err := m.db.ExecContext(ctx, q, string(ms.ID), string(ms.IndustrialCapitalID), ms.SellingMarketID, ms.BuyingMarketID); err != nil {
		return circulation.MarketSeparation{}, err
	}
	return ms, nil
}

// isDuplicate reports whether err is a MySQL duplicate-key error (1062).
func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}
