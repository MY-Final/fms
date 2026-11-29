package asset

import (
	"fms-go/internal/common/api"

	"github.com/shopspring/decimal"
)

type AssetItemCreateDTO struct {
	Name            string           `json:"name"`
	Kind            string           `json:"kind"`
	CategoryID      *api.ID          `json:"categoryId"`
	LocationID      *api.ID          `json:"locationId"`
	Brand           string           `json:"brand"`
	Model           string           `json:"model"`
	Spec            string           `json:"spec"`
	Barcode         string           `json:"barcode"`
	SN              string           `json:"sn"`
	Unit            string           `json:"unit"`
	Quantity        *decimal.Decimal `json:"quantity"`
	WarnQuantity    *decimal.Decimal `json:"warnQuantity"`
	PurchasePrice   *decimal.Decimal `json:"purchasePrice"`
	CurrentValue    *decimal.Decimal `json:"currentValue"`
	PurchaseDate    *api.Date        `json:"purchaseDate"`
	WarrantyEnd     *api.Date        `json:"warrantyEnd"`
	ExpireDate      *api.Date        `json:"expireDate"`
	Currency        string           `json:"currency"`
	PurchaseChannel string           `json:"purchaseChannel"`
	Status          string           `json:"status"`
	Tags            string           `json:"tags"`
	Remark          string           `json:"remark"`
}

type AssetItemUpdateDTO struct {
	Name            string           `json:"name"`
	CategoryID      *api.ID          `json:"categoryId"`
	LocationID      *api.ID          `json:"locationId"`
	Brand           string           `json:"brand"`
	Model           string           `json:"model"`
	Spec            string           `json:"spec"`
	Barcode         string           `json:"barcode"`
	SN              string           `json:"sn"`
	Unit            string           `json:"unit"`
	Quantity        *decimal.Decimal `json:"quantity"`
	WarnQuantity    *decimal.Decimal `json:"warnQuantity"`
	PurchasePrice   *decimal.Decimal `json:"purchasePrice"`
	CurrentValue    *decimal.Decimal `json:"currentValue"`
	PurchaseDate    *api.Date        `json:"purchaseDate"`
	WarrantyEnd     *api.Date        `json:"warrantyEnd"`
	ExpireDate      *api.Date        `json:"expireDate"`
	Currency        string           `json:"currency"`
	PurchaseChannel string           `json:"purchaseChannel"`
	Status          string           `json:"status"`
	Tags            string           `json:"tags"`
	Remark          string           `json:"remark"`
}

type AssetItemQueryDTO struct {
	Keyword    string    `json:"keyword"`
	CategoryID *api.ID   `json:"categoryId"`
	LocationID *api.ID   `json:"locationId"`
	Kind       string    `json:"kind"`
	Status     string    `json:"status"`
	FromDate   *api.Date `json:"fromDate"`
	ToDate     *api.Date `json:"toDate"`
	SortBy     string    `json:"sortBy"`
	SortOrder  string    `json:"sortOrder"`
}

type AssetStatusUpdateDTO struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

type CategoryCreateDTO struct {
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	ParentID *api.ID `json:"parentId"`
	Icon     string  `json:"icon"`
	Sort     *int    `json:"sort"`
	Remark   string  `json:"remark"`
}

type CategoryUpdateDTO struct {
	Name   string `json:"name"`
	Code   string `json:"code"`
	Icon   string `json:"icon"`
	Sort   *int   `json:"sort"`
	Remark string `json:"remark"`
}

type LocationCreateDTO struct {
	Name     string  `json:"name"`
	ParentID *api.ID `json:"parentId"`
	Sort     *int    `json:"sort"`
	Remark   string  `json:"remark"`
}

type LocationUpdateDTO struct {
	Name   string `json:"name"`
	Sort   *int   `json:"sort"`
	Remark string `json:"remark"`
}

type AttachmentQueryDTO struct {
	BizType string `json:"bizType"`
	BizID   api.ID `json:"bizId"`
}

type UploadInitDTO struct {
	BizType     string `json:"bizType"`
	BizID       api.ID `json:"bizId"`
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
	ContentType string `json:"contentType"`
	FileMD5     string `json:"fileMd5"`
}

type ShoppingStockInDTO struct {
	Quantity  *decimal.Decimal `json:"quantity"`
	UnitPrice *decimal.Decimal `json:"unitPrice"`
}

type AssetItemVO struct {
	ID              api.ID       `json:"id"`
	AssetCode       *string      `json:"assetCode"`
	Kind            string       `json:"kind"`
	CategoryID      api.ID       `json:"categoryId"`
	CategoryName    *string      `json:"categoryName"`
	LocationID      api.ID       `json:"locationId"`
	LocationName    *string      `json:"locationName"`
	Name            string       `json:"name"`
	Brand           *string      `json:"brand"`
	Model           *string      `json:"model"`
	Spec            *string      `json:"spec"`
	Barcode         *string      `json:"barcode"`
	SN              *string      `json:"sn"`
	Unit            string       `json:"unit"`
	Quantity        api.Decimal  `json:"quantity"`
	WarnQuantity    *api.Decimal `json:"warnQuantity"`
	PurchasePrice   *api.Decimal `json:"purchasePrice"`
	CurrentValue    *api.Decimal `json:"currentValue"`
	Currency        string       `json:"currency"`
	PurchaseChannel *string      `json:"purchaseChannel"`
	PurchaseDate    *api.Date    `json:"purchaseDate"`
	WarrantyEnd     *api.Date    `json:"warrantyEnd"`
	ExpireDate      *api.Date    `json:"expireDate"`
	Status          string       `json:"status"`
	Tags            *string      `json:"tags"`
	Remark          *string      `json:"remark"`
	CreateTime      api.Time     `json:"createTime"`
}

type AssetStatsVO struct {
	TotalCount    int64       `json:"totalCount"`
	TotalValue    api.Decimal `json:"totalValue"`
	ExpiringCount int64       `json:"expiringCount"`
	LentCount     int64       `json:"lentCount"`
}

type CategoryVO struct {
	ID       api.ID       `json:"id"`
	ParentID api.ID       `json:"parentId"`
	Name     string       `json:"name"`
	Code     *string      `json:"code"`
	Level    int8         `json:"level"`
	Path     string       `json:"path"`
	Icon     *string      `json:"icon"`
	Sort     int          `json:"sort"`
	Remark   *string      `json:"remark"`
	Children []CategoryVO `json:"children"`
}

type LocationVO struct {
	ID       api.ID       `json:"id"`
	ParentID api.ID       `json:"parentId"`
	Name     string       `json:"name"`
	Level    int8         `json:"level"`
	Path     string       `json:"path"`
	Sort     int          `json:"sort"`
	Remark   *string      `json:"remark"`
	Children []LocationVO `json:"children"`
}

type StockLogVO struct {
	ID             api.ID      `json:"id"`
	BizType        string      `json:"bizType"`
	ChangeQuantity api.Decimal `json:"changeQuantity"`
	BeforeQuantity api.Decimal `json:"beforeQuantity"`
	AfterQuantity  api.Decimal `json:"afterQuantity"`
	BeforeStatus   *string     `json:"beforeStatus"`
	AfterStatus    *string     `json:"afterStatus"`
	OperUserID     *api.ID     `json:"operUserId"`
	OperTime       api.Time    `json:"operTime"`
	Remark         *string     `json:"remark"`
}

type AttachmentVO struct {
	ID              api.ID   `json:"id"`
	BizType         string   `json:"bizType"`
	BizID           api.ID   `json:"bizId"`
	FileName        string   `json:"fileName"`
	FileSize        int64    `json:"fileSize"`
	ContentType     *string  `json:"contentType"`
	FileMD5         *string  `json:"fileMd5"`
	StorageProvider string   `json:"storageProvider"`
	URL             *string  `json:"url"`
	DownloadURL     *string  `json:"downloadUrl"`
	CreateTime      api.Time `json:"createTime"`
}

type UploadInitVO struct {
	SessionID     *api.ID `json:"sessionId"`
	Instant       bool    `json:"instant"`
	AttachmentID  *api.ID `json:"attachmentId"`
	PartSize      int64   `json:"partSize"`
	TotalParts    int     `json:"totalParts"`
	UploadedParts []int   `json:"uploadedParts"`
	FileName      string  `json:"fileName"`
}

type UploadStatusVO struct {
	SessionID     api.ID  `json:"sessionId"`
	Status        string  `json:"status"`
	AttachmentID  *api.ID `json:"attachmentId"`
	FileSize      int64   `json:"fileSize"`
	PartSize      int64   `json:"partSize"`
	TotalParts    int     `json:"totalParts"`
	UploadedParts []int   `json:"uploadedParts"`
	FileName      string  `json:"fileName"`
}
