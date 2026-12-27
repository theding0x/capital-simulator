-- +goose Up
-- Ch. 32 (#614, R-1f734f): final_firms = initial_firms - sum(firms_absorbed).
-- The Lancashire steps absorb 983 of 1000 firms, leaving 17, not 217.
UPDATE accumulation_trajectories
   SET final_firms = 17
 WHERE id = '5eed000000000000003201';

-- +goose Down
UPDATE accumulation_trajectories
   SET final_firms = 217
 WHERE id = '5eed000000000000003201';
