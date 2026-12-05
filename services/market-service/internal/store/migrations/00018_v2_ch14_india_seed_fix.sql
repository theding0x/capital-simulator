-- +goose Up

-- #526 (R-ee9ff6): the England–India seed now follows Marx's own figures
-- (Ch. 14): "Suppose a commodity is shipped to India. This requires, say,
-- four months. Let us assume that the selling time is equal to zero, i.e.,
-- the commodities are made to order and are paid for on delivery to the
-- agent of the producer. The return of the money (no matter in what form)
-- requires another four months. Thus it takes altogether eight months
-- before a capital can again function as productive capital".
--
-- 00008 had a 365-day selling phase split into 250 days of communication
-- lag, 50 of buyer search, 50 of bargaining and 15 of settlement; none of
-- those figures is in the text. The 1870 rows (phase 1412, detail 1415) are
-- left as an illustration of the telegraph; they are not Marx's figures,
-- and neither are 00008's quoted lines ("12 to 18 months", "the less
-- surplus-value is produced"), which are not in Ch. 14.

-- Four months out: 1850-01-01 to 1850-05-01 (120 days = 172 800 minutes),
-- all of it transit, the selling time proper zero.
UPDATE selling_phases SET closed_at = '1850-05-01 00:00:00.000000'
    WHERE id = '5eed000000000000001411';

UPDATE selling_phase_details
    SET transit_minutes = 172800, communication_lag_minutes = 0,
        buyer_search_minutes = 0, bargaining_minutes = 0,
        legal_settlement_minutes = 0, total_minutes = 172800
    WHERE id = '5eed000000000000001413';

-- Four months for the money's return: 1850-05-01 to 1850-08-29 (120 days).
INSERT INTO buying_phases
    (id, turnover_time_id, industrial_capital_id, money_circuit_id,
     opened_at, closed_at, market_location)
VALUES
    ('5eed000000000000001416',
     '5eed000000000000001401', '5eed000000000000001414', '',
     '1850-05-01 00:00:00.000000', '1850-08-29 00:00:00.000000', 'london-bombay');

INSERT INTO buying_phase_details
    (id, buying_phase_id, turnover_time_id, industrial_capital_id,
     market_id, market_distance_meters, transit_minutes, communication_lag_minutes,
     supplier_search_minutes, order_processing_minutes, legal_settlement_minutes,
     total_minutes, created_at)
VALUES
    ('5eed000000000000001417',
     '5eed000000000000001416', '5eed000000000000001401', '5eed000000000000001414',
     'london-bombay', 9000000, 172800, 0,
     0, 0, 0,
     172800, '1850-05-01 00:00:00.000000');

-- The turnover's times are the sums of its closed phases, as the store
-- derives them: selling = 120 days (1850) + 30 days (the illustrative 1870
-- phase 1412) = 150 days; buying = 120 days. (00008's 525600000000000 was
-- minutes x 1e9, about six days.)
UPDATE turnover_times
    SET selling_time_nanos = 12960000000000000, buying_time_nanos = 10368000000000000
    WHERE id = '5eed000000000000001401';

-- +goose Down

UPDATE turnover_times
    SET selling_time_nanos = 525600000000000, buying_time_nanos = 0
    WHERE id = '5eed000000000000001401';

DELETE FROM buying_phase_details WHERE id IN ('5eed000000000000001417');
DELETE FROM buying_phases WHERE id IN ('5eed000000000000001416');

UPDATE selling_phase_details
    SET transit_minutes = 0, communication_lag_minutes = 360000,
        buyer_search_minutes = 72000, bargaining_minutes = 72000,
        legal_settlement_minutes = 21600, total_minutes = 525600
    WHERE id = '5eed000000000000001413';

UPDATE selling_phases SET closed_at = '1851-01-01 00:00:00.000000'
    WHERE id = '5eed000000000000001411';
