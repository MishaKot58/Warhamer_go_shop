INSERT INTO users (full_name, email, password_hash, role) VALUES ('Администратор', 'admin@warhammer.shop', '$2a$10$T0E3u6Nc4LtGUkBIzxaFluRF8NBMDTLMfMo1I7bKXaH5Pdgqt.a6K', 'admin');

INSERT INTO categories (id, name) VALUES
    (1, 'Стартовые наборы'),
    (2, 'Combat Patrol'),
    (3, 'Kill Team'),
    (4, 'Персонажи'),
    (5, 'Наборы красок');

INSERT INTO products (name, price, stock, category_id, description, image_url) VALUES
    ('Warhammer 40,000: Ultimate Starter Set', 27990, 5, 1, 'Большой стартовый набор по Warhammer 40,000 для двух игроков.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/Games_Workshop_New/Warhammer_40k/15_08/WH40K_Ultimate_Starter_Set-480x480.webp'),
    ('Warhammer 40,000: Introductory Set', 9990, 10, 1, 'Недорогой набор для знакомства с игрой.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2026/09-09-2026/40-04/00-480x480.webp'),
    ('Age of Sigmar: Starter Set', 12990, 8, 1, 'Стартовый набор по Warhammer Age of Sigmar.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2024/0710/aos-starter-set/aos-starter-set-00-480x480.webp'),
    ('The Old World: Core Set', 29990, 4, 1, 'Базовый набор для игры в The Old World.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2026/09-09-2026/05-08/00-480x480.webp'),
    ('Combat Patrol: Dark Angels', 19990, 6, 2, 'Готовый отряд Dark Angels для первой армии.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2024/0204/combat-patrol-dark-angels-480x480.webp'),
    ('Combat Patrol: Ultramarines', 19990, 6, 2, 'Готовый отряд Ultramarines для первой армии.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2025/31-10-25/73-558/00-480x480.webp'),
    ('Combat Patrol: Orks', 17990, 7, 2, 'Орки: стартовый отряд для быстрой игры.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2024/0807/combat-patrol-orks-480x480.webp'),
    ('Combat Patrol: Necrons', 21990, 5, 2, 'Стартовый отряд Некронов.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/40000/armii-ksenosov/necrons/combat-patrol-necrons000-480x480.webp'),
    ('Kill Team: Starter Set', 14990, 9, 3, 'Стартовый набор для скирмиш-игры Kill Team.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2024/0412/kill-team-starter-set-00-480x480.webp'),
    ('Kill Team: Kasrkin', 8990, 10, 3, 'Отряд Касркинов для Kill Team.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2024/0412/kill-team-kasrkin-00-480x480.webp'),
    ('Kill Team: Deathwatch', 8990, 10, 3, 'Отряд Deathwatch для Kill Team.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2025/19-11-2025/103-93/00-480x480.webp'),
    ('Ultramarines Roboute Guilliman', 9990, 3, 4, 'Примарх Ультрамаринов Робаут Жиллиман.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/Games_Workshop_New/Warhammer_40k/Space_Marines/WH40k_U_Roboute_Guilliman-480x480.webp'),
    ('Dark Angels: Lion El''Johnson', 9990, 3, 4, 'Примарх Тёмных Ангелов Лев Эль''Джонсон.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/Games_Workshop_New/Warhammer_40k/Dark%20Angels/Dark_Angels_Lion_ElJohnson-480x480.webp'),
    ('World Eaters: Angron, Daemon Primarch of Khorne', 19990, 2, 4, 'Ангрон, демон-примарх Кхорна.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/Games_Workshop_New/Temp/230623/HG/Angron_Daemon_Primarch_Of_Khorne_00-480x480.webp'),
    ('Space Marines: Intercessors and Paints', 4990, 15, 5, 'Миниатюры Intercessors и краски Citadel для старта.', 'https://hobbygames.ru/image/cache/hobbygames_beta/data/-new/games-workshop/-renders/2026/09-09-2026/60-11/00-480x480.webp');
