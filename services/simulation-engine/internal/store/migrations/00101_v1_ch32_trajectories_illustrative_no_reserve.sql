-- +goose Up
-- Ch. 32 (#582, R-7c63f9): the Lancashire, banking and railroad trajectories
-- are illustrative (Marx gives no firm counts or capitals for them), and
-- their reserve_army_size was the absorbed firms' workers, which stay
-- employed by the absorbing capital. The reserve army follows Ch. 25's
-- labour-demand function (Ch. 32), so with no organic-composition path
-- recorded here it is 0.
UPDATE accumulation_trajectories
   SET name = 'Lancashire cotton, 1820-1880 (illustrative)', reserve_army_size = 0
 WHERE id = '5eed000000000000003201' AND name = 'Lancashire cotton, 1820-1880';
UPDATE accumulation_trajectories
   SET name = 'English banking, 1810-1900 (illustrative)', reserve_army_size = 0
 WHERE id = '5eed000000000000003202' AND name = 'English banking, 1810-1900';
UPDATE accumulation_trajectories
   SET name = 'American railroads, 1860-1900 (illustrative)', reserve_army_size = 0
 WHERE id = '5eed000000000000003203' AND name = 'American railroads, 1860-1900';

-- +goose Down
UPDATE accumulation_trajectories
   SET name = 'Lancashire cotton, 1820-1880', reserve_army_size = 17400
 WHERE id = '5eed000000000000003201' AND name = 'Lancashire cotton, 1820-1880 (illustrative)';
UPDATE accumulation_trajectories
   SET name = 'English banking, 1810-1900', reserve_army_size = 9270
 WHERE id = '5eed000000000000003202' AND name = 'English banking, 1810-1900 (illustrative)';
UPDATE accumulation_trajectories
   SET name = 'American railroads, 1860-1900', reserve_army_size = 24000
 WHERE id = '5eed000000000000003203' AND name = 'American railroads, 1860-1900 (illustrative)';
