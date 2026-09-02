CREATE UNIQUE INDEX users_email_unique_idx
ON users (LOWER(email));

CREATE UNIQUE INDEX users_phone_unique_idx
ON users (phone)
WHERE phone IS NOT NULL;
