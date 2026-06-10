package handler

import (
	"encoding/csv"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"moneynote/internal/price"
	"moneynote/internal/service"
)

// PortHandler exposes CSV import/export and on-demand rate refresh.
type PortHandler struct {
	db   *gorm.DB
	base string
}

// NewPortHandler constructs a PortHandler.
func NewPortHandler(db *gorm.DB, base string) *PortHandler {
	return &PortHandler{db: db, base: base}
}

// ExportCSV streams all transactions as a UTF-8 CSV (with BOM for Excel).
func (h *PortHandler) ExportCSV(c *gin.Context) {
	rows, err := service.ExportTransactions(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="transactions.csv"`)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM
	w := csv.NewWriter(c.Writer)
	_ = w.WriteAll(rows)
	w.Flush()
}

// ImportCSV ingests an uploaded CSV file (multipart field "file").
func (h *PortHandler) ImportCSV(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "请上传 CSV 文件 (字段名 file)")
		return
	}
	f, err := file.Open()
	if err != nil {
		fail(c, http.StatusBadRequest, "无法读取文件")
		return
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		fail(c, http.StatusBadRequest, "CSV 解析失败: "+err.Error())
		return
	}
	if len(records) > 0 {
		stripBOM(records[0])
	}
	res, err := service.ImportTransactions(h.db, h.base, records)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, res)
}

// RefreshRates pulls fresh FX rates and returns the updated latest rates.
func (h *PortHandler) RefreshRates(c *gin.Context) {
	if err := price.RefreshAll(h.db, h.base); err != nil {
		fail(c, http.StatusBadGateway, "汇率获取失败: "+err.Error())
		return
	}
	rates, err := service.ListLatestRates(h.db)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, rates)
}

// stripBOM removes a leading UTF-8 BOM from the first CSV cell, which Excel adds.
func stripBOM(first []string) {
	if len(first) > 0 && len(first[0]) >= 3 &&
		first[0][0] == 0xEF && first[0][1] == 0xBB && first[0][2] == 0xBF {
		first[0] = first[0][3:]
	}
}
