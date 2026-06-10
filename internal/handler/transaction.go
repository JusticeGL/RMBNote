package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/model"
	"moneynote/internal/service"
)

// TransactionHandler exposes transaction CRUD and listing.
type TransactionHandler struct {
	db   *gorm.DB
	base string
}

// NewTransactionHandler constructs a TransactionHandler.
func NewTransactionHandler(db *gorm.DB, base string) *TransactionHandler {
	return &TransactionHandler{db: db, base: base}
}

// txnRequest is the wire payload for create/update.
type txnRequest struct {
	Type        model.TxnType `json:"type"`
	Amount      int64         `json:"amount"`
	AccountID   uint          `json:"accountId"`
	ToAccountID *uint         `json:"toAccountId"`
	ToAmount    int64         `json:"toAmount"`
	CategoryID  *uint         `json:"categoryId"`
	MemberID    *uint         `json:"memberId"`
	Date        string        `json:"date"`
	Payee       string        `json:"payee"`
	Note        string        `json:"note"`
	TagIDs      []uint        `json:"tagIds"`
}

func (r *txnRequest) toInput() *service.TxnInput {
	date := r.Date
	if date == "" {
		date = today()
	}
	return &service.TxnInput{
		Type:        r.Type,
		Amount:      r.Amount,
		AccountID:   r.AccountID,
		ToAccountID: r.ToAccountID,
		ToAmount:    r.ToAmount,
		CategoryID:  r.CategoryID,
		MemberID:    r.MemberID,
		Date:        date,
		Payee:       r.Payee,
		Note:        r.Note,
		TagIDs:      r.TagIDs,
	}
}

// List returns a filtered, paginated page of transactions.
func (h *TransactionHandler) List(c *gin.Context) {
	f := service.TxnFilter{
		DateFrom:   c.Query("from"),
		DateTo:     c.Query("to"),
		AccountID:  queryUint(c, "accountId"),
		CategoryID: queryUint(c, "categoryId"),
		MemberID:   queryUint(c, "memberId"),
		TagID:      queryUint(c, "tagId"),
		Type:       c.Query("type"),
		Page:       queryInt(c, "page", 1),
		Limit:      queryInt(c, "limit", 20),
	}
	items, total, err := service.ListTransactions(h.db, f)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	okMeta(c, items, gin.H{"total": total, "page": f.Page, "limit": f.Limit})
}

// Create inserts a transaction. When the caller logged in with a per-member
// PIN and did not specify a member, the entry is auto-attributed to them.
func (h *TransactionHandler) Create(c *gin.Context) {
	var req txnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	in := req.toInput()
	if in.MemberID == nil {
		if v, exists := c.Get("memberId"); exists {
			mid := v.(uint)
			in.MemberID = &mid
		}
	}
	t, err := service.CreateTransaction(h.db, h.base, in)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, t)
}

// Update overwrites a transaction.
func (h *TransactionHandler) Update(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	var req txnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	t, err := service.UpdateTransaction(h.db, h.base, id, req.toInput())
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, t)
}

// Delete removes a transaction.
func (h *TransactionHandler) Delete(c *gin.Context) {
	id, okID := idParam(c)
	if !okID {
		return
	}
	if err := service.DeleteTransaction(h.db, id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	ok(c, gin.H{"deleted": true})
}
