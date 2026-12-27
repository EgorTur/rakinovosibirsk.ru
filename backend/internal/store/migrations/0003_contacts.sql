-- 0003_contacts.sql: confirmed public contacts.

UPDATE contacts
SET label = 'Телефон',
    value = '+7 961 219-17-71',
    url = 'tel:+79612191771',
    is_active = TRUE
WHERE kind = 'phone';

UPDATE contacts
SET label = 'WhatsApp',
    value = 'Написать в WhatsApp',
    url = 'https://wa.me/79612191771',
    is_active = TRUE
WHERE kind = 'whatsapp';

DELETE FROM contacts WHERE kind = 'telegram';

INSERT INTO contacts (kind, label, value, url, sort_order, is_active)
SELECT 'vk', 'VK', 'vk.ru/love_is_154', 'https://vk.ru/love_is_154', 30, TRUE
WHERE NOT EXISTS (SELECT 1 FROM contacts WHERE kind = 'vk');
