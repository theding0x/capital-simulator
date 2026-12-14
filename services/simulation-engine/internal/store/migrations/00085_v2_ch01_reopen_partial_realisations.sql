-- +goose Up
-- Vol. II Ch. 1 (#579): a circuit closes at M′ only when the cumulative
-- proceeds equal W(C′) = value_original + value_surplus. Legacy rows closed
-- at 'M-prime' by a partial sale (realised_pence < W(C′)) would report
-- closed with unrealised value outstanding; move them back to the C′—M′
-- realisation moment ('C-M-prime'). Fully realised rows are untouched.
UPDATE money_circuits
SET moment = 'C-M-prime'
WHERE moment = 'M-prime'
  AND realised_pence IS NOT NULL
  AND value_original IS NOT NULL
  AND value_surplus IS NOT NULL
  AND realised_pence < value_original + value_surplus;

-- +goose Down
-- Deliberately a no-op. The Up step keeps no marker of which rows it reopened,
-- and a reopened circuit is correct state: re-closing it at 'M-prime' would
-- restore the inconsistency (closed with unrealised value). Rows that were
-- legitimately closed before the Up are fully realised and never matched it.
SELECT 1;
