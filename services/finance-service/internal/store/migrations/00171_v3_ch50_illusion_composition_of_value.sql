-- +goose Up
-- Ch. 50's central illusion, missing from the seed (#611 R-7298d7): "it would
-- be a mistake to state the converse, namely, that the value of wages, rate of
-- profit and rate of rent form independent constituent elements of value".
INSERT INTO `competition_illusions` (`id`,`name`,`surface_appearance`,`real_relation`,`produced_by`,`created_at`) VALUES
    ('5eed000000000000005007', 'Wages, profit and rent compose value', 'the price of the commodity is formed by adding together independently determined wages, profit and rent', 'the value is given first and divided among them: 400c + 100v + 150s = 650, and with wages at 150 the newly produced value is still 250 and the product still 650', 'revenue_form', '1894-01-01 00:00:00.000000');
INSERT INTO `value_appearance_contrasts` (`id`,`illusion_id`,`surface`,`reality`,`created_at`) VALUES
    ('5eed000000000000005008', '5eed000000000000005007', 'higher wages make the commodity worth more', 'higher wages leave less of the same value for profit and rent', '1894-01-01 00:00:00.000000');

-- +goose Down
DELETE FROM `value_appearance_contrasts` WHERE `id` = '5eed000000000000005008';
DELETE FROM `competition_illusions` WHERE `id` = '5eed000000000000005007';
