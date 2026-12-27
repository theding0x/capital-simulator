-- +goose Up
-- R-627182. Vol. III Ch. 47, section IV: the other way out of money-rent, "the
-- former possessor buying himself free from his rent obligation and ... his
-- transformation into an independent peasant with complete ownership of the
-- land he tills". No rent form follows (to_stage 0).
INSERT INTO `historical_rent_transitions` (`id`,`from_stage`,`to_stage`,`preconditions`,`driving_force`,`outcome_branch`,`created_at`) VALUES
    ('5eed000000000000004707', 3, 0, 'money-rent under contract; land acquires a price and becomes alienable', 'the possessor buys himself free from the rent obligation', 'peasant_freehold', '1894-01-01 00:00:00.000000');

-- +goose Down
DELETE FROM `historical_rent_transitions` WHERE `id` = '5eed000000000000004707';
