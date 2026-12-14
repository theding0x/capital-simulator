-- +goose Up
-- Vol. II Ch. 3 — the seeded C″ at constant composition (#580, R-a7d79d).
--
-- The 00030 seed closed SpinningMill1871Extended (5eed…030b) on an invented
-- C″ of c = £450, v = £50, s = £78: all £78 of capitalised surplus went into
-- constant capital with no additional labour-power, which is a change in the
-- composition of capital, not the case Marx states, "reproduction on an
-- extended scale, productivity remaining otherwise constant".
--
-- At the opening composition c : v = 372 : 50 the £78 divides into £68.76 of
-- additional means of production and £9.24 of additional labour-power. The
-- rate of surplus-value stays 156% (7800 / 5000), so s rises with v:
--   c″ = 37200 + 6876 = 44076
--   v″ =  5000 +  924 =  5924
--   s″ = 5924 × 1.56  =  9241 (truncated)
--   C″ = 59241p at 5d per lb = 11,848 lbs.
-- The terminal capital-value traces to the opening one:
-- c″ + v″ = 50000 = c + v + capitalised (L-Cp1).
UPDATE commodity_circuits
   SET terminal_constant = 44076,
       terminal_variable = 5924,
       terminal_surplus  = 9241,
       terminal_pounds   = 11848
 WHERE id = '5eed000000000000030b'
   AND terminal_constant = 45000
   AND terminal_variable = 5000
   AND terminal_surplus  = 7800
   AND terminal_capitalised = 7800;

-- +goose Down
UPDATE commodity_circuits
   SET terminal_constant = 45000,
       terminal_variable = 5000,
       terminal_surplus  = 7800,
       terminal_pounds   = 11560
 WHERE id = '5eed000000000000030b'
   AND terminal_constant = 44076
   AND terminal_variable = 5924
   AND terminal_surplus  = 9241
   AND terminal_capitalised = 7800;
