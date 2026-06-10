package service

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"moneynote/internal/model"
)

// csvHeader is the column order for transaction import/export.
var csvHeader = []string{
	"date", "type", "account", "amount", "currency",
	"toAccount", "toAmount", "category", "member", "payee", "note", "tags",
}

// CSVHeader exposes the export/import column order.
func CSVHeader() []string { return csvHeader }

// yuan formats minor units as a plain decimal string (e.g. 12345 -> "123.45").
func yuan(minor int64) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	s := fmt.Sprintf("%d.%02d", minor/100, minor%100)
	if neg {
		return "-" + s
	}
	return s
}

// parseYuan turns a decimal string of currency units into minor units.
func parseYuan(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int64(math.Round(f * 100)), nil
}

// ExportTransactions returns CSV rows (header first) for every transaction.
func ExportTransactions(db *gorm.DB) ([][]string, error) {
	var txns []model.Transaction
	if err := db.Preload("Tags").Order("date, id").Find(&txns).Error; err != nil {
		return nil, err
	}
	accounts, err := accountNames(db)
	if err != nil {
		return nil, err
	}
	cats, err := categoryNames(db)
	if err != nil {
		return nil, err
	}
	members, err := memberNames(db)
	if err != nil {
		return nil, err
	}

	rows := [][]string{csvHeader}
	for _, t := range txns {
		toAccount := ""
		if t.ToAccountID != nil {
			toAccount = accounts[*t.ToAccountID]
		}
		category := ""
		if t.CategoryID != nil {
			category = cats[*t.CategoryID]
		}
		member := ""
		if t.MemberID != nil {
			member = members[*t.MemberID]
		}
		tagNames := make([]string, 0, len(t.Tags))
		for _, tag := range t.Tags {
			tagNames = append(tagNames, tag.Name)
		}
		rows = append(rows, []string{
			t.Date, string(t.Type), csvSafe(accounts[t.AccountID]), yuan(t.Amount), t.CurrencyCode,
			csvSafe(toAccount), yuan(t.ToAmount), csvSafe(category), csvSafe(member),
			csvSafe(t.Payee), csvSafe(t.Note), csvSafe(strings.Join(tagNames, "|")),
		})
	}
	return rows, nil
}

// csvSafe defuses spreadsheet formula injection: a free-text cell beginning
// with a character a spreadsheet would treat as a formula is prefixed with a
// single quote so Excel/Sheets render it as literal text.
func csvSafe(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// ImportResult summarises a CSV import.
type ImportResult struct {
	Imported int      `json:"imported"`
	Failed   int      `json:"failed"`
	Errors   []string `json:"errors"`
}

// ImportTransactions parses CSV rows (header first) and creates transactions,
// resolving accounts by name (must exist) and find-or-creating categories,
// members and tags.
func ImportTransactions(db *gorm.DB, base string, records [][]string) (ImportResult, error) {
	var res ImportResult
	if len(records) < 2 {
		return res, nil
	}
	accounts, err := accountIDsByName(db)
	if err != nil {
		return res, err
	}
	for i, row := range records[1:] {
		lineNo := i + 2
		in, err := rowToInput(db, row, accounts)
		if err != nil {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("第%d行: %s", lineNo, err.Error()))
			continue
		}
		if _, err := CreateTransaction(db, base, in); err != nil {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("第%d行: %s", lineNo, err.Error()))
			continue
		}
		res.Imported++
	}
	return res, nil
}

func rowToInput(db *gorm.DB, row []string, accounts map[string]uint) (*TxnInput, error) {
	if len(row) < len(csvHeader) {
		return nil, fmt.Errorf("列数不足")
	}
	date, typ := strings.TrimSpace(row[0]), strings.TrimSpace(row[1])
	acctID, ok := accounts[strings.TrimSpace(row[2])]
	if !ok {
		return nil, fmt.Errorf("账户「%s」不存在", row[2])
	}
	amount, err := parseYuan(row[3])
	if err != nil {
		return nil, fmt.Errorf("金额无效")
	}
	in := &TxnInput{
		Type:      model.TxnType(typ),
		Amount:    amount,
		AccountID: acctID,
		Date:      date,
		Payee:     strings.TrimSpace(row[9]),
		Note:      strings.TrimSpace(row[10]),
	}
	if typ == string(model.TxnTransfer) {
		toID, ok := accounts[strings.TrimSpace(row[5])]
		if !ok {
			return nil, fmt.Errorf("转入账户「%s」不存在", row[5])
		}
		in.ToAccountID = &toID
		toAmount, err := parseYuan(row[6])
		if err != nil {
			return nil, fmt.Errorf("到账金额无效")
		}
		in.ToAmount = toAmount
	}
	if name := strings.TrimSpace(row[7]); name != "" && typ != string(model.TxnTransfer) {
		kind := model.CategoryExpense
		if typ == string(model.TxnIncome) {
			kind = model.CategoryIncome
		}
		id, err := findOrCreateCategory(db, name, kind)
		if err != nil {
			return nil, err
		}
		in.CategoryID = &id
	}
	if name := strings.TrimSpace(row[8]); name != "" {
		id, err := findOrCreateMember(db, name)
		if err != nil {
			return nil, err
		}
		in.MemberID = &id
	}
	if tags := strings.TrimSpace(row[11]); tags != "" {
		for _, name := range strings.Split(tags, "|") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			t, err := CreateTag(db, name)
			if err != nil {
				return nil, err
			}
			in.TagIDs = append(in.TagIDs, t.ID)
		}
	}
	return in, nil
}

func findOrCreateCategory(db *gorm.DB, name string, kind model.CategoryKind) (uint, error) {
	var c model.Category
	err := db.Where("name = ? AND kind = ?", name, kind).First(&c).Error
	if err == nil {
		return c.ID, nil
	}
	c = model.Category{Name: name, Kind: kind}
	if err := db.Create(&c).Error; err != nil {
		return 0, err
	}
	return c.ID, nil
}

func findOrCreateMember(db *gorm.DB, name string) (uint, error) {
	var m model.Member
	err := db.Where("name = ?", name).First(&m).Error
	if err == nil {
		return m.ID, nil
	}
	m = model.Member{Name: name}
	if err := db.Create(&m).Error; err != nil {
		return 0, err
	}
	return m.ID, nil
}

func accountNames(db *gorm.DB) (map[uint]string, error) {
	var accs []model.Account
	if err := db.Find(&accs).Error; err != nil {
		return nil, err
	}
	m := make(map[uint]string, len(accs))
	for _, a := range accs {
		m[a.ID] = a.Name
	}
	return m, nil
}

func accountIDsByName(db *gorm.DB) (map[string]uint, error) {
	var accs []model.Account
	if err := db.Find(&accs).Error; err != nil {
		return nil, err
	}
	m := make(map[string]uint, len(accs))
	for _, a := range accs {
		m[a.Name] = a.ID
	}
	return m, nil
}

func memberNames(db *gorm.DB) (map[uint]string, error) {
	var ms []model.Member
	if err := db.Find(&ms).Error; err != nil {
		return nil, err
	}
	m := make(map[uint]string, len(ms))
	for _, mem := range ms {
		m[mem.ID] = mem.Name
	}
	return m, nil
}
