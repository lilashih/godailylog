# godailylog

`godailylog` 是一個以 Go 標準函式庫實作的日誌套件，支援按日換檔、Gzip 壓縮、同步輸出至主控台、等級過濾，以及 Context 與 JSON 欄位。


## ▍安裝
```sh
go get github.com/lilashih/godailylog
```


## ▍快速開始

以下範例將日誌寫入 `logs/app-YYYY-MM-DD.log`，並開啟舊檔壓縮功能：
```go
package main

import (
	"log"
	"path/filepath"

	"github.com/lilashih/godailylog"
)

func main() {
	// 取得日誌存放的絕對路徑
	dir, err := filepath.Abs("logs")
	if err != nil {
		log.Fatalf("取得路徑失敗: %v", err)
	}

	// 初始化日誌實例
	logger, err := godailylog.New(godailylog.Options{
		Dir:         dir,
		Prefix:      "app-",
		CompressOld: true,                           // 自動壓縮舊日誌
		Flags:       log.LstdFlags | log.Lshortfile, // 包含日期、時間、檔案行號
		OnError: func(err error) {
			log.Printf("[godailylog 錯誤] %v", err)
		},
	})
	if err != nil {
		log.Fatalf("初始化 Logger 失敗: %v", err)
	}
	defer logger.Close()

	// 輸出各等級日誌
	logger.Info("應用程式啟動成功")
	logger.Infof("日誌儲存目錄：%s", logger.Dir())
	logger.Warn("這是一則警告訊息")
}
```

執行後，日誌會寫入 `logs/app-YYYY-MM-DD.log`，此範例未設定 `Console`，所以主控台不會顯示日誌：

```text
2026/11/27 12:00:00 main.go:<行號>: INFO: 應用程式啟動成功
2026/11/27 12:00:00 main.go:<行號>: INFO: 日誌儲存目錄：<logs 的絕對路徑>
2026/11/27 12:00:00 main.go:<行號>: WARN: 這是一則警告訊息
```


## ▍配置選項（Options）

`godailylog.New` 接受 `Options` 結構體進行初始化設定：

| 欄位 | 型別 | 預設值 | 必填 | 說明 |
| :--- | :--- | :--- | :---: | :--- |
| `Dir` | `string` | 無 | **是** | 日誌目錄的**絕對路徑**，不存在時會嘗試以 `0755` 權限自動建立，實際權限仍受系統設定影響。 |
| `Prefix` | `string` | 無 | **是** | 檔名前綴，僅允許英數字、底線與連字號（正則：`^[A-Za-z0-9_-]+$`）。 |
| `CompressOld` | `bool` | `false` | 否 | 若為 `true`，會在建立 logger 及日期切換後的首次寫入時，將同前綴且日期較早的 `.log` 壓縮為 `.log.gz`。 |
| `Console` | `io.Writer` | `nil` | 否 | 額外輸出目標（如主控台顯示 `os.Stdout`）。設為 `nil` 則僅寫入檔案。 |
| `Flags` | `int` | `0` | 否 | Go 標準庫 `log.Logger` 標籤，例如 `log.LstdFlags` 或 `log.Lshortfile`。設為 `0` 時不加日期或來源位置。 |
| `MinLevel` | `Level` | `LevelDebug` | 否 | 最低寫入等級，低於此等級的日誌將被過濾忽略。 |
| `ContextExtractor`| `ContextExtractor` | `nil` | 否 | 從 `context.Context` 提取結構化欄位的回呼函式。 |
| `OnError` | `func(error)` | `nil` | 否 | 檔案寫入、輪轉或壓縮失敗時的錯誤通知回呼。 |


## ▍日誌等級

`godailylog` 提供四種程度等級，每個等級均提供「一般寫入」、「格式化寫入」與「Web 請求追蹤」三種呼叫模式：

| 等級 | 等級常數 | 一般寫入 | 格式化寫入 (`f`) | Web 請求追蹤 (Context)  |
| :--- | :--- | :--- | :--- | :--- |
| **DEBUG** | `godailylog.LevelDebug` | `logger.Debug(msg, fields...)` | `logger.Debugf(fmt, args...)` | `logger.DebugContext(ctx, msg, fields...)` |
| **INFO** | `godailylog.LevelInfo` | `logger.Info(msg, fields...)` | `logger.Infof(fmt, args...)` | `logger.InfoContext(ctx, msg, fields...)` |
| **WARN** | `godailylog.LevelWarn` | `logger.Warn(msg, fields...)` | `logger.Warnf(fmt, args...)` | `logger.WarnContext(ctx, msg, fields...)` |
| **ERROR** | `godailylog.LevelError` | `logger.Error(msg, fields...)` | `logger.Errorf(fmt, args...)` | `logger.ErrorContext(ctx, msg, fields...)` |

**方法指南**：
- **一般寫入**：直接呼叫 `logger.Info("訊息")`，若需要附加 JSON 結構化欄位，第二個參數可傳入 `godailylog.Fields{...}`。
- **格式化寫入**：呼叫 `logger.Infof("使用者 %s", name)`，若同時需要結構化欄位，可搭配 `With` 鏈式呼叫，例如 `logger.With(fields).Infof(...)`。
- **Web 請求追蹤**：可在 `Gin`、`Echo` 或原生 `net/http` 中，使用 `*Context` 系列方法傳入請求上下文，讓日誌系統搭配 `ContextExtractor` 自動注入 Request ID 等追蹤資訊。
- **同時相容標準庫常用方法**：`Print`、`Printf`、`Println`（以 `INFO` 輸出），以及會終止程式的 `Fatal`、`Fatalf`、`Fatalln`（`os.Exit(1)`）與 `Panic`、`Panicf`、`Panicln`。


### 設定與動態解析等級

可透過 `MinLevel` 設定最低日誌等級，過濾低於該等級的訊息，並搭配 `ParseLevel` 將字串解析為對應的日誌等級，方便從環境變數或設定檔動態載入：
- `ParseLevel` 不區分大小寫，會去除字串前後空白，若無法辨識指定值，則預設回傳 `LevelInfo`。
- `MinLevel` 只在建立 logger 時設定，`With` 與 `WithContext` 衍生的 logger 均會沿用原有設定，不會改變最低日誌等級。

```go
// 支援 debug, info, warn/warning, error（不分大小寫）
minLevel := godailylog.ParseLevel("warn") 

logger, err := godailylog.New(godailylog.Options{
	Dir:      dir,
	Prefix:   "app-",
	MinLevel: minLevel,
})
if err != nil {
	log.Fatal(err)
}
defer logger.Close()

logger.Debug("此則訊息會被過濾")
logger.Info("此則訊息也會被過濾")
logger.Warn("此則訊息會被寫入！")
```

產生的日誌只會新增以下一行，`DEBUG` 與 `INFO` 訊息會被過濾：

```text
WARN: 此則訊息會被寫入！
```


## ▍結構化 JSON 格式

`godailylog` 支援結構化日誌，只要在記錄時提供欄位資料，套件就會自動將其序列化為 JSON，並簡潔地附加在日誌訊息尾端：

```text
2026/11/26 12:00:00 INFO: 使用者登入成功 {"ip":"192.168.1.1","userId":1001}
```

### 1. 單次寫入附加欄位

可直接在 `Info`、`Debug`、`Warn`、`Error` 等一般方法中，將 `godailylog.Fields` 作為第二個參數傳入：

```go
logger.Info("訂單處理完成", godailylog.Fields{
	"orderId": "ORD-20261126-001",
	"amount":  599,
	"success": true,
})

logger.Info("下一筆日誌")
```

日誌內容：
```text
INFO: 訂單處理完成 {"amount":599,"orderId":"ORD-20261126-001","success":true}
INFO: 下一筆日誌
```

如果是格式化字串（`Infof`、`Debugf` 等），可搭配 `With` 鏈式調用：
```go
logger.With(godailylog.Fields{"amount": 599}).Infof("訂單 %s 扣款成功", orderId)
```

日誌內容：
```text
INFO: 訂單 ORD-20261126-001 扣款成功 {"amount":599}
```

### 2. 使用 With 綁定固定欄位

如果某個模組、服務或排程工作的所有日誌都需要帶有相同的欄位（例如 `module`、`workerId`），可使用 `logger.With(fields)`。

`With` 會回傳一個**綁定指定欄位的全新 Logger 實例**，原本的 logger 保持乾淨不受影響：

```go
// 建立帶有固定模組欄位的獨立 logger
orderLogger := logger.With(godailylog.Fields{"module": "order-service"})
orderLogger.Info("訂單建立")
orderLogger.Warn("訂單庫存不足")

// 原本的 logger 乾淨不受影響
logger.Info("系統健康檢查")

// 也可以將 With 的固定欄位與單次寫入的欄位混用
orderLogger.InfoContext(nil, "支付回呼成功", godailylog.Fields{"tradeNo": "TX-12345"})
```

日誌內容：
```text
INFO: 訂單建立 {"module":"order-service"}
WARN: 訂單庫存不足 {"module":"order-service"}
INFO: 系統健康檢查
INFO: 支付回呼成功 {"module":"order-service","tradeNo":"TX-12345"}
```

**注意事項**：
- **欄位作用範圍**：只有透過 `With` 回傳的新 logger 寫入時才會帶有這些欄位。
- **共用寫入器**：新衍生的 logger 與原 logger 共用底層的檔案寫入器與關閉狀態，呼叫任一方的 `Close()` 都會關閉底層檔案。
- **不可變複製**：`With` 會複製 map 本身，後續修改傳入的 map 不會影響已建立的 logger。若欄位值為指標或可變參照型別，呼叫端需自行注意並行安全。


## ▍Context 與 Web 框架整合（ContextExtractor）

在 Go Web 應用程式（如 `Gin`、`Echo`、`Chi` 或原生 `net/http`）中，每個 `HTTP` 請求的追蹤資訊（如 Request ID、Trace ID、User ID、Client IP）通常透過 `context.Context` 在 `Middleware`、`Service` 與 `Handler` 之間傳遞。

`godailylog` 提供 `ContextExtractor` 機制，能夠自動從 `context.Context` 提取這些追蹤資訊，並轉化為結構化 JSON 欄位附加到日誌後方，無須在每行日誌手動拼裝或傳入。


### 1. 什麼是 ContextExtractor？

`ContextExtractor` 是一個自訂函式型別，定義如下：

```go
type ContextExtractor func(ctx context.Context) map[string]any
```

- **輸入**：請求當前的 `context.Context`。
- **輸出**：欲附加到該筆日誌的資訊，若該 Context 無對應資料或無需記錄，回傳 `nil` 或空 map 即可。
- **生效時機**：在建立 `Logger` 時於 `godailylog.Options` 設定，之後凡是帶有 `Context` 的日誌寫入操作（如 `WithContext` 或 `*Context` 系列方法），都會自動執行此函式提取欄位。

#### 範例：

```go
type ctxKey string
const requestIDKey ctxKey = "requestID"
const userIDKey    ctxKey = "userID"

// 定義提取規則：從 Context 取出 requestID 與 userID
extractor := func(ctx context.Context) map[string]any {
    fields := make(map[string]any)

    if reqID, ok := ctx.Value(requestIDKey).(string); ok && reqID != "" {
        fields["requestId"] = reqID
    }
    if uid, ok := ctx.Value(userIDKey).(int64); ok && uid > 0 {
        fields["userId"] = uid
    }

    if len(fields) == 0 {
        return nil // 無資料時回傳 nil，不附加額外欄位
    }
    return fields
}

// 在初始化時注入
logger, err := godailylog.New(godailylog.Options{
    Dir:              dir,
    Prefix:           "app-",
    ContextExtractor: extractor,
})
```


### 2. 兩種核心使用方式

設定好 `ContextExtractor` 後，可透過以下兩種方式觸發 `Context` 欄位提取：

以下範例沿用上一節的 `extractor`，並假設 `ctx` 同時包含 Request ID 與 User ID：

```go
ctx := context.WithValue(context.Background(), requestIDKey, "req-123")
ctx = context.WithValue(ctx, userIDKey, int64(42))
```

#### 模式 A：使用 WithContext 綁定請求（推薦在 Middleware 使用）

適合在 `HTTP Middleware` 中為當前請求建立專屬的 `logger` 實例，透過 `WithContext(ctx)` 產生的 `logger` 保留該請求的 `Context`，後續所有呼叫（即使是普通的 `Info`、`Warn`）都會自動帶上 `Context` 欄位：

```go
// 1. 在 Gin Middleware 綁定（c 為 *gin.Context）
reqLogger := logger.WithContext(ctx)
c.Set("logger", reqLogger)

// 2. 後續業務邏輯直接使用，自動帶出 requestId 等欄位
reqLogger := c.MustGet("logger").(*godailylog.Logger)
reqLogger.Info("開始處理訂單")
```

日誌內容：
```text
INFO: 開始處理訂單 {"requestId":"req-123","userId":42}
```

#### 模式 B：使用 *Context 方法單次傳入

若不想在請求間傳遞 `logger` 實例，亦可直接使用全域 `logger`，並於呼叫時傳入 `ctx`：

```go
logger.InfoContext(ctx, "開始處理請求")
logger.ErrorContext(ctx, "請求處理失敗", godailylog.Fields{"reason": "timeout"})
```

日誌內容：
```text
INFO: 開始處理請求 {"requestId":"req-123","userId":42}
ERROR: 請求處理失敗 {"reason":"timeout","requestId":"req-123","userId":42}
```


### 3. Context 優先權規則

當同時使用 `WithContext` 與 `*Context` 方法時，`Context` 的選用優先順序如下：

1. **`*Context` 傳入非 `nil` 的 Context**：優先使用本次呼叫傳入的 Context。
2. **`*Context` 傳入 `nil`**：自動退回使用當初 `WithContext(ctx)` 保存的 Context。
3. **未設定 `ContextExtractor`**：無論 Context 是否存在，皆不會自動擷取任何欄位。



### 4. 整合範例

#### 範例一：Gin 框架整合（Middleware 自動注入 Request ID）

```go
package main

import (
	"context"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lilashih/godailylog"
)

type ctxKey string
const requestIDKey ctxKey = "requestID"

func main() {
	dir, _ := filepath.Abs("logs")

	// 1. 初始化 Logger 並註冊全域 ContextExtractor
	appLog, err := godailylog.New(godailylog.Options{
		Dir:         dir,
		Prefix:      "gin-app-",
		CompressOld: true,
		// 從傳入的 Context 自動提取欄位
		ContextExtractor: func(ctx context.Context) map[string]any {
            // 日誌內容附加欄位 requestId
			if reqID, ok := ctx.Value(requestIDKey).(string); ok {
				return map[string]any{"requestId": reqID} 
			}
			return nil
		},
	})
	if err != nil {
		panic(err)
	}
	defer appLog.Close()

	r := gin.New()

	// 2. 註冊 Gin 日誌 Middleware
	r.Use(func(c *gin.Context) {
		// 取得或產生 Request ID
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}

		// 將 Request ID 注入 request.Context
		ctx := context.WithValue(c.Request.Context(), requestIDKey, reqID)
		c.Request = c.Request.WithContext(ctx)

		// 建立該次請求專用的 Request Logger，並存入 Gin 上下文 Context
		reqLogger := appLog.WithContext(ctx)
		c.Set("logger", reqLogger)

		c.Next()

		// 請求結束時記錄到日誌
		reqLogger.InfoContext(nil, "HTTP 請求完成", godailylog.Fields{
			"status": c.Writer.Status(),
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"ip":     c.ClientIP(),
		})
	})

	// 3. 在業務 Handler 中使用
	r.GET("/api/v1/user", func(c *gin.Context) {
		// 從 Gin 上下文取出已綁定 Request ID 的 logger
		logger := c.MustGet("logger").(*godailylog.Logger)

		logger.Info("正在查詢使用者資料")
		logger.InfoContext(nil, "查詢成功", godailylog.Fields{"userId": 9527})

		c.JSON(http.StatusOK, gin.H{"id": 9527, "name": "Alice"})
	})

	r.Run(":8080")
}
```

日誌內容：
```t
INFO: 正在查詢使用者資料 {"requestId":"req-987654"}
INFO: 查詢成功 {"requestId":"req-987654","userId":9527}
INFO: HTTP 請求完成 {"ip":"127.0.0.1","method":"GET","path":"/api/v1/user","requestId":"req-987654","status":200}
```

#### 範例二：Go 原生 net/http 整合

```go
package main

import (
	"context"
	"log"
	"net/http"
	"path/filepath"

	"github.com/lilashih/godailylog"
)

type ctxKey string
const requestIDKey ctxKey = "requestID"

func main() {
	dir, err := filepath.Abs("logs")
	if err != nil {
		log.Fatal(err)
	}

	logger, err := godailylog.New(godailylog.Options{
		Dir:    dir,
		Prefix: "web-",
		ContextExtractor: func(ctx context.Context) map[string]any {
            // 日誌內容附加欄位 requestId
			if id, ok := ctx.Value(requestIDKey).(string); ok {
				return map[string]any{"requestId": id}
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Close()

	// HTTP Handler 範例
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		// 將標頭的 Request ID 注入 Context
		ctx := context.WithValue(r.Context(), requestIDKey, r.Header.Get("X-Request-ID"))
		
		// 模式 A：透過 WithContext 建立單次請求專用 logger
		reqLogger := logger.WithContext(ctx)
		reqLogger.Info("開始處理使用者資料")

		// 模式 B：亦可直接呼叫 InfoContext 傳入 r.Context()
		logger.InfoContext(ctx, "處理完成", godailylog.Fields{"userId": 42})

		w.WriteHeader(http.StatusNoContent)
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Printf("HTTP 伺服器已停止：%v", err)
	}
}
```

日誌內容：
```text
INFO: 開始處理使用者資料 {"requestId":"req-987654"}
INFO: 處理完成 {"requestId":"req-987654","userId":42}
```

### 5. 欄位合併優先級

當多個來源包含同名鍵（Key）時，優先權覆蓋規則如下：

1. **單次呼叫傳入的 Fields**（最高優先權，例如 `Info(msg, Fields{...})` 或 `InfoContext(ctx, msg, Fields{...})`）
2. **透過 `With(fields)` 附加的固定 Fields**
3. **`ContextExtractor` 從 Context 萃取的欄位**（最低優先權）

若單次呼叫傳入多個 `Fields`，後面的同名欄位會覆蓋前面的，若欄位值無法序列化為 JSON，訊息仍會正常寫入，但整組欄位會改為包含 `!error` 的錯誤提示。



## ▍自動按日換檔與歷史日誌壓縮

### 1. 每日自動換檔（Lazy Rotation）

`godailylog` 依本機日期自動建立日誌檔，並採用延遲換檔機制，無須額外設定排程。

- **檔名格式**：`<Prefix>YYYY-MM-DD.log`，例如 `app-2026-11-26.log`。

- **延遲換檔**：日期變更時不會立即切換檔案，而是在下一筆通過 `MinLevel` 等級過濾的日誌寫入時，自動切換至對應日期的檔案，被過濾的日誌不會觸發換檔。

- **追加寫入**：同一天重新啟動程式時，會以追加模式 `Append Mode` 開啟當日日誌檔，保留既有內容，不會覆寫或清空。

### 2. 自動壓縮歷史日誌（CompressOld）

啟用 `CompressOld: true` 後，`godailylog` 會在建立 `logger` 及日期換檔成功時，自動掃描並壓縮符合條件的歷史日誌。

- **壓縮條件**：僅處理相同檔名前綴、日期格式有效，且日期早於目前寫入日期的 `.log` 檔案。

- **壓縮格式**：將符合條件的日誌壓縮為同名 `.log.gz`，並保留來源檔案的最後修改時間，壓縮成功後，才會移除原始 `.log` 檔案。

- **檔案衝突處理**：若同名 `.log.gz` 已存在，則保留雙方檔案，不進行覆寫，並透過 `OnError` 回呼通報衝突。

- **保留策略**：僅負責壓縮歷史日誌，不會依保留天數自動刪除舊檔案。

注意： 多個執行中的 `logger` 若共用相同的日誌目錄與檔名前綴，可能在壓縮過程中互相干擾。建議為不同實例配置獨立的日誌目錄或前綴，以避免檔案操作衝突。


## ▍主控台同步輸出與 ANSI 色彩處理

`godailylog` 支援將日誌同步輸出至檔案與主控台，只需透過 `Console` 指定輸出目標：

```go
logger, err := godailylog.New(godailylog.Options{
	Dir:     dir,
	Prefix:  "app-",
	Console: os.Stdout, // 同步至主控台
})
if err != nil {
	log.Fatal(err)
}
defer logger.Close()
```

之後只要寫入日誌，便會同時寫入主控台：
```go
logger.Info("應用程式啟動")
```

輸出：
```text
INFO: 應用程式啟動
```

### ANSI 色彩與輸出行為

- **檔案輸出**：自動移除 `ANSI CSI` 控制序列（如 `\x1b[31m`），避免色彩控制碼影響日誌可讀性，但不會過濾所有類型的終端機控制碼。

- **主控台輸出**：保留原始訊息中的 `ANSI` 控制碼，支援既有色彩效果，但不會主動為日誌添加顏色。

- **寫入順序**：優先寫入日誌檔案，成功後才同步輸出至 `Console`，若檔案寫入失敗，該筆日誌便不會輸出至主控台。


## ▍錯誤處理與併發安全

`godailylog` 提供明確的錯誤回報機制，並透過內部同步控制與非同步錯誤回呼，降低並行寫入時的競爭與死鎖風險。

### 1. 錯誤處理與通報機制

依據錯誤發生的階段與類型，`godailylog` 採用不同的回報方式：

- **初始化錯誤**：若日誌目錄不是絕對路徑、檔名前綴包含不合法字元，或無法建立目錄、開啟日誌檔案，`godailylog.New` 會立即回傳錯誤，不會觸發 `OnError`。
  
- **寫入期間的錯誤通知（OnError）**：當檔案寫入、日期換檔或歷史日誌壓縮失敗時，會透過 `OnError` 回呼通知。初始化期間的壓縮錯誤會在 `New` 返回前同步回報；寫入期間的錯誤則採非同步回呼，因此可能晚於寫入方法返回。
  
- **同步取得寫入錯誤（Output）**：若需要直接檢查寫入結果，可使用 `Output(calldepth, msg)`。此方法以 `INFO` 等級寫入日誌，並回傳檔案或 `Console` 的寫入錯誤，一般的 `Info`、`Print` 等方法則不提供錯誤回傳值。
- **其他錯誤**：`Console` 寫入失敗不會觸發 `OnError`，`Close()` 錯誤僅透過回傳值提供，不會另外呼叫錯誤回呼。

### 2. 死鎖防護與併發安全

`godailylog` 透過內部鎖保護日誌檔案寫入，並調整錯誤回呼的執行方式，避免回呼操作阻塞日誌寫入流程。

- **死鎖防護**：內部寫入器（dailyWriter）會在執行 `OnError` 前釋放自身的鎖，避免回呼再次操作同一個 `logger` 時產生死鎖。
  
- **非同步錯誤回呼**：寫入期間的錯誤會透過 `goroutine` 非同步通知，不會等待回呼執行完畢，避免回呼再次使用同一個 `logger` 時卡住寫入路徑；各次回呼的執行順序不保證與錯誤發生順序一致。由於 `Fatal` 會立即呼叫 `os.Exit(1)`，因此無法保證尚未完成的非同步回呼一定會執行。
  
- **並行寫入安全**：同一個 `logger` 的檔案寫入會經過內部同步處理，避免多個 `goroutine` 同時寫入造成資料交錯。

注意： 內部同步機制不涵蓋所有外部資源。若 `Fields` 包含可變的參照型別、`ContextExtractor` 存取共用資料，或自訂的 `Console writer` 同時被其他程式碼使用，呼叫端仍須自行確保並行存取安全。


## ▍完整範例

專案提供完整的多 Logger 配置範例，請參閱 [example/main.go](example/main.go)。

在專案根目錄執行：

```sh
go run ./example
```
