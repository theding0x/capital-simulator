-- +goose Up
-- #582 (R-194c3e). Vol. III Ch. 36. The seeds carried invented rates (48% for
-- Rome, 24% for the Middle Ages). Marx gives no Roman rate (text l.90 only says
-- patrician usury ruined the plebeians): 3600 becomes 0 = rate unstated. For the
-- Middle Ages he says the usual rate from the 12th to the 14th century did not
-- exceed 20% (l.181-183): 3601 becomes 2000. The modern 800 is illustrative
-- (James I's cap of 8% is l.680).
UPDATE `usurers_capitals`
    SET `interest_rate_bp` = 0,
        `description` = 'Usury in ancient Rome ruined plebeians and small producers alike; patrician creditors held the debtor''s person as security. Marx states no Roman interest rate, so the rate is recorded as 0 (unstated). No wage labour existed: the surplus was extracted by slavery and tribute, not the purchase of labour-power.'
    WHERE `id` = '5eed000000000000003600'
      AND `interest_rate_bp` = 4800;

UPDATE `usurers_capitals`
    SET `interest_rate_bp` = 2000,
        `description` = 'Medieval usury operated beneath the formal prohibition of the Church. In Italy 40% had to be paid sometimes, but the usual rate from the 12th to the 14th century did not exceed 20% (Ch. 36). The borrowers were peasants burdened by bad harvests, petty producers needing tools, and feudal lords financing wars. The surplus was feudal ground-rent, not surplus-value; wage labour was embryonic at best.'
    WHERE `id` = '5eed000000000000003601'
      AND `interest_rate_bp` = 2400;

UPDATE `usurers_capitals`
    SET `description` = 'With the consolidation of the capitalist mode of production, usury capital was subordinated under industrial capital through the banking system. The rate of interest is now disciplined by the average rate of profit. The 8% rate is illustrative (the nearest figure in Ch. 36 is James I''s legal cap of 8%). Wage labour is universal; surplus-value is the source of all interest.'
    WHERE `id` = '5eed000000000000003602'
      AND `interest_rate_bp` = 800;

-- +goose Down
UPDATE `usurers_capitals`
    SET `interest_rate_bp` = 4800,
        `description` = 'Usury in ancient Rome operated at rates of 48% per annum or more, ruining plebeians and small producers alike. The creditor, a patrician or a wealthy equestrian, held the debtor''s person as security; default could mean debt bondage. No wage labour existed: the surplus was extracted by slavery and tribute, not the purchase of labour-power.'
    WHERE `id` = '5eed000000000000003600'
      AND `interest_rate_bp` = 0;

UPDATE `usurers_capitals`
    SET `interest_rate_bp` = 2400,
        `description` = 'Medieval usury operated beneath the formal prohibition of the Church. Montes pietatis, Jewish moneylenders, and the Italian merchant-bankers all charged rates of 24% or more. The borrowers were peasants burdened by bad harvests, petty producers needing tools, and feudal lords financing wars. The surplus was feudal ground-rent, not surplus-value; wage labour was embryonic at best.'
    WHERE `id` = '5eed000000000000003601'
      AND `interest_rate_bp` = 2000;

UPDATE `usurers_capitals`
    SET `description` = 'With the consolidation of the capitalist mode of production, usury capital was subordinated under industrial capital through the banking system. The rate of interest is now disciplined by the average rate of profit: usurers can no longer bleed the productive capitalist dry, for competition among money-lenders compresses interest to the fraction of profit that the industrial capitalist can afford to surrender. Wage labour is universal; surplus-value is the source of all interest.'
    WHERE `id` = '5eed000000000000003602';
