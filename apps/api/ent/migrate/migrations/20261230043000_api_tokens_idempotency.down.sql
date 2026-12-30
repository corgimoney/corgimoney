DROP INDEX transaction_household_id_client_mutation_id;
ALTER TABLE transactions DROP COLUMN source;
ALTER TABLE transactions DROP COLUMN client_mutation_id;
DROP TABLE api_tokens;
