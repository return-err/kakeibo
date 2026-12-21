package postgres

import "database/sql"

func EnsureSchema(db *sql.DB) error {
	err := createAccountsTable(db)
	if err != nil {
		return err
	}
	err = createJournalEntriesTable(db)
	if err != nil {
		return err
	}
	err = createJournalLinesTable(db)
	if err != nil {
		return err
	}
	err = seedAccounts(db)
	if err != nil {
		return err
	}

	return nil
}

func createAccountsTable(db *sql.DB) error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS accounts (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		code VARCHAR(10) NOT NULL UNIQUE,
		name VARCHAR(100) NOT NULL UNIQUE,
		account_type VARCHAR(20) NOT NULL
			CHECK (account_type IN ('ASSET', 'LIABILITY', 'EQUITY', 'REVENUE', 'EXPENSE')),
		normal_balance VARCHAR(10) NOT NULL
			CHECK (normal_balance IN ('DEBIT', 'CREDIT'))
	)
	`
	_, err := db.Exec(createSQL)
	return err
}

func createJournalEntriesTable(db *sql.DB) error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS journal_entries (
	    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	    transaction_date DATE NOT NULL,
	    description TEXT NOT NULL,
	    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT'
	        CHECK (status IN ('DRAFT', 'POSTED', 'VOID'))
	)
	`
	_, err := db.Exec(createSQL)
	return err
}

func createJournalLinesTable(db *sql.DB) error {
	createSQL := `
	CREATE TABLE IF NOT EXISTS journal_lines (
	    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	    journal_entry_id UUID NOT NULL
	        REFERENCES journal_entries(id) ON DELETE CASCADE,
	    account_id UUID NOT NULL
	        REFERENCES accounts(id) ON DELETE RESTRICT,
	    debit NUMERIC(18, 2) NOT NULL DEFAULT 0.00
	        CHECK (debit >= 0),
	    credit NUMERIC(18, 2) NOT NULL DEFAULT 0.00
	        CHECK (credit >= 0),
	    CONSTRAINT chk_debit_xor_credit
	        CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))
	)
	`
	_, err := db.Exec(createSQL)
	return err
}

func seedAccounts(db *sql.DB) error {
	seeds := []struct {
		code, name, accType, balance string
	}{
		{"1010", "現金", "ASSET", "DEBIT"},
		{"1020", "普通預金", "ASSET", "DEBIT"},
		{"2010", "クレジットカード未払", "LIABILITY", "CREDIT"},
		{"3010", "元入金", "EQUITY", "CREDIT"},
		{"4010", "給料", "REVENUE", "CREDIT"},
		{"5010", "食費", "EXPENSE", "DEBIT"},
		{"5020", "日用品費", "EXPENSE", "DEBIT"},
		{"5030", "旅費交通費", "EXPENSE", "DEBIT"},
		{"5040", "水道光熱費", "EXPENSE", "DEBIT"},
		{"5050", "通信費", "EXPENSE", "DEBIT"},
	}

	for _, s := range seeds {
		_, err := db.Exec(`
			INSERT INTO accounts (code, name, account_type, normal_balance)	
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (code) DO NOTHING
		`, s.code, s.name, s.accType, s.balance)
		if err != nil {
			return err
		}
	}

	return nil
}
