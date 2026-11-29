package godailylog

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewWritesFileAndConsole(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer
	logger, err := New(Options{Dir: dir, Prefix: "log-", Console: &console, Flags: log.LstdFlags})
	if err != nil {
		t.Fatal(err)
	}
	logger.Print("\x1b[31m訊息\x1b[0m")
	logger.Printf("編號：%d", 7)
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "log-"+time.Now().Format(dateLayout)+".log")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	pattern := `^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} INFO: 訊息\n\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} INFO: 編號：7\n$`
	if matched, _ := regexp.Match(pattern, data); !matched {
		t.Fatalf("日誌檔案格式不符預期：%q", string(data))
	}
	if !strings.Contains(console.String(), "\x1b[31m") {
		t.Fatalf("主控台應保留 ANSI 色彩碼：%q", console.String())
	}
	if _, err := logger.writer.Write([]byte("x")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("關閉後應拒絕寫入：%v", err)
	}
}

func TestContextExtractorAndFields(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	type testCtxKey struct{}
	extractor := func(ctx context.Context) map[string]any {
		if val, ok := ctx.Value(testCtxKey{}).(string); ok {
			return map[string]any{"reqId": val}
		}
		return nil
	}

	logger, err := New(Options{
		Dir:              dir,
		Prefix:           "test-",
		Console:          &console,
		ContextExtractor: extractor,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	ctx := context.WithValue(context.Background(), testCtxKey{}, "abc-123")
	logger.InfoContext(ctx, "HTTP 請求完成", Fields{"code": 200, "duration": 15})

	out := console.String()
	if !strings.Contains(out, "INFO: HTTP 請求完成") {
		t.Fatalf("格式不符: %s", out)
	}
	if !strings.Contains(out, `"reqId":"abc-123"`) || !strings.Contains(out, `"code":200`) || !strings.Contains(out, `"duration":15`) {
		t.Fatalf("結構化欄位未正確序列化: %s", out)
	}
}

func TestWithContextChaining(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{Dir: dir, Prefix: "chain-", Console: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	logger.WithContext(context.Background()).With(Fields{"user": "admin"}).Warn("權限警告")
	out := console.String()
	if !strings.Contains(out, "WARN: 權限警告 {\"user\":\"admin\"}") {
		t.Fatalf("鏈式調用格式不符: %s", out)
	}
}

func TestWithImmutability(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{Dir: dir, Prefix: "imm-", Console: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	parent := logger.With(Fields{"app": "test"})
	child1 := parent.With(Fields{"reqId": "1"})
	child2 := parent.With(Fields{"reqId": "2"})

	console.Reset()
	parent.Info("parent log")
	if strings.Contains(console.String(), "reqId") {
		t.Fatalf("parent logger 不應含有 child 欄位: %s", console.String())
	}

	console.Reset()
	child1.Info("child1 log")
	if !strings.Contains(console.String(), `"app":"test"`) || !strings.Contains(console.String(), `"reqId":"1"`) {
		t.Fatalf("child1 應繼承 parent 欄位並包含自身欄位: %s", console.String())
	}

	console.Reset()
	child2.Info("child2 log")
	if strings.Contains(console.String(), `"reqId":"1"`) {
		t.Fatalf("child2 不應受 child1 影響: %s", console.String())
	}
}

func TestFormattedMethods(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{Dir: dir, Prefix: "fmt-", Console: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	logger.Debugf("debug %d", 1)
	logger.Infof("info %s", "hello")
	logger.Warnf("warn %v", true)
	logger.Errorf("error %s", "fail")

	out := console.String()
	if !strings.Contains(out, "DEBUG: debug 1") {
		t.Fatalf("Debugf 格式錯誤: %s", out)
	}
	if !strings.Contains(out, "INFO: info hello") {
		t.Fatalf("Infof 格式錯誤: %s", out)
	}
	if !strings.Contains(out, "WARN: warn true") {
		t.Fatalf("Warnf 格式錯誤: %s", out)
	}
	if !strings.Contains(out, "ERROR: error fail") {
		t.Fatalf("Errorf 格式錯誤: %s", out)
	}
}

func TestContextLoggerAlias(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(Options{Dir: dir, Prefix: "alias-"})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	var cl *ContextLogger = logger.WithContext(context.Background())
	cl.Info("alias works")
}

func TestBasicMethodsWithFields(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{Dir: dir, Prefix: "fields-", Console: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	logger.Debug("除錯事件", Fields{"step": 1})
	logger.Info("訂單處理完成", Fields{"orderId": "ORD-001", "amount": 599})
	logger.Warn("庫存偏低", Fields{"remaining": 2})
	logger.Error("扣款失敗", Fields{"code": "ERR_CARD", "retry": false})

	out := console.String()
	if !strings.Contains(out, `DEBUG: 除錯事件 {"step":1}`) {
		t.Fatalf("Debug 附帶欄位不符: %s", out)
	}
	if !strings.Contains(out, `INFO: 訂單處理完成`) || !strings.Contains(out, `"orderId":"ORD-001"`) || !strings.Contains(out, `"amount":599`) {
		t.Fatalf("Info 附帶欄位不符: %s", out)
	}
	if !strings.Contains(out, `WARN: 庫存偏低 {"remaining":2}`) {
		t.Fatalf("Warn 附帶欄位不符: %s", out)
	}
	if !strings.Contains(out, `ERROR: 扣款失敗`) || !strings.Contains(out, `"code":"ERR_CARD"`) || !strings.Contains(out, `"retry":false`) {
		t.Fatalf("Error 附帶欄位不符: %s", out)
	}
}

func TestLoggerOutputCallerDepth(t *testing.T) {
	var console bytes.Buffer
	logger, err := New(Options{
		Dir:     t.TempDir(),
		Prefix:  "output-",
		Console: &console,
		Flags:   log.Lshortfile,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	_ = logger.Output(2, "測試 Output 來源")
	out := console.String()
	t.Logf("Output result: %s", out)
	if !strings.Contains(out, "dailylog_test.go:") {
		t.Fatalf("logger.Output(2) 應顯示呼叫端檔名 dailylog_test.go，但輸出為：%s", out)
	}
}

func TestMinLevelFilter(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{
		Dir:      dir,
		Prefix:   "level-",
		Console:  &console,
		MinLevel: LevelWarn,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	logger.Debug("不應出現 debug")
	logger.Info("不應出現 info")
	logger.Warn("應該出現 warn")
	logger.Error("應該出現 error")

	out := console.String()
	if strings.Contains(out, "不應出現") {
		t.Fatalf("低於 MinLevel 的日誌未被過濾: %s", out)
	}
	if !strings.Contains(out, "應該出現 warn") || !strings.Contains(out, "應該出現 error") {
		t.Fatalf("合格等級日誌未輸出: %s", out)
	}
}

func TestFlagsControlSource(t *testing.T) {
	for _, tc := range []struct {
		name       string
		flags      int
		wantSource bool
	}{
		{name: "顯示來源", flags: log.LstdFlags | log.Lshortfile, wantSource: true},
		{name: "隱藏來源", flags: log.LstdFlags},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var console bytes.Buffer
			logger, err := New(Options{
				Dir:     t.TempDir(),
				Prefix:  "log-",
				Console: &console,
				Flags:   tc.flags,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer logger.Close()
			logger.Print("來源測試")
			gotSource := strings.Contains(console.String(), "dailylog_test.go:")
			if gotSource != tc.wantSource {
				t.Fatalf("來源顯示錯誤：%q", console.String())
			}
		})
	}
}

func TestCompressionOnOpen(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "log-2025-01-01.log")
	other := filepath.Join(dir, "migrate-2025-01-01.log")
	if err := os.WriteFile(old, []byte("舊日誌"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("保留"), 0600); err != nil {
		t.Fatal(err)
	}
	logger, err := New(Options{Dir: dir, Prefix: "log-", CompressOld: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("舊檔應被移除：%v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("其他前綴檔案不可壓縮：%v", err)
	}
	file, err := os.Open(old + ".gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	data, err := io.ReadAll(gz)
	if err != nil || string(data) != "舊日誌" {
		t.Fatalf("壓縮內容錯誤：%q，%v", data, err)
	}
}

func TestRotationCompressesPreviousDay(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(Options{Dir: dir, Prefix: "log-", CompressOld: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()
	previous := logger.writer.currentPath
	logger.Print("前一天")
	logger.writer.now = func() time.Time { return time.Now().AddDate(0, 0, 1) }
	logger.Print("隔天")
	if previous == logger.writer.currentPath {
		t.Fatal("日期切換後應使用新檔案")
	}
	if _, err := os.Stat(previous + ".gz"); err != nil {
		t.Fatalf("前一天日誌應被壓縮：%v", err)
	}
	if _, err := os.Stat(logger.writer.currentPath); err != nil {
		t.Fatalf("新日期日誌應存在：%v", err)
	}
}

func TestCompressionPreservesFutureDatedLog(t *testing.T) {
	dir := t.TempDir()
	future := filepath.Join(dir, "log-2099-01-01.log")
	if err := os.WriteFile(future, []byte("未來日期日誌"), 0600); err != nil {
		t.Fatal(err)
	}
	logger, err := New(Options{Dir: dir, Prefix: "log-", CompressOld: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()
	if _, err := os.Stat(future); err != nil {
		t.Fatalf("初始化時應保留未來日期檔案：%v", err)
	}
	if _, err := os.Stat(future + ".gz"); !os.IsNotExist(err) {
		t.Fatalf("未來日期檔案不應被壓縮：%v", err)
	}
}

func TestClockRollbackPreservesCurrentLog(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(Options{Dir: dir, Prefix: "log-", CompressOld: true})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()
	current := logger.writer.currentPath
	logger.Info("原日期")
	logger.writer.now = func() time.Time { return time.Date(2020, 1, 1, 12, 0, 0, 0, time.Local) }
	logger.Info("時鐘回調")
	if _, err := os.Stat(current); err != nil {
		t.Fatalf("時鐘回調後應保留原日期檔案：%v", err)
	}
	if _, err := os.Stat(current + ".gz"); !os.IsNotExist(err) {
		t.Fatalf("時鐘回調後不應壓縮原日期檔案：%v", err)
	}
	logger.writer.now = time.Now
	logger.Info("時鐘恢復")
	data, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "原日期") || !strings.Contains(string(data), "時鐘恢復") {
		t.Fatalf("時鐘恢復後應繼續寫入原日期檔案：%q", data)
	}
}

func TestInvalidOptions(t *testing.T) {
	if _, err := New(Options{Dir: "relative", Prefix: "log-"}); err == nil {
		t.Fatal("相對目錄應被拒絕")
	}
	if _, err := New(Options{Dir: t.TempDir(), Prefix: "../log"}); err == nil {
		t.Fatal("不安全前綴應被拒絕")
	}
}

func TestJSONMarshalErrorFallback(t *testing.T) {
	dir := t.TempDir()
	var console bytes.Buffer

	logger, err := New(Options{Dir: dir, Prefix: "err-", Console: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	// json.Marshal cannot serialize a channel.
	logger.With(Fields{"unserializable": make(chan int)}).Info("測試序列化失敗")

	out := console.String()
	if !strings.Contains(out, "!error") || !strings.Contains(out, "json marshal failed") {
		t.Fatalf("序列化失敗時應包含錯誤提示，但輸出為：%s", out)
	}
}

func TestRotationErrorReportedToOnError(t *testing.T) {
	dir := t.TempDir()
	var reportedErr error
	var errMu sync.Mutex

	logger, err := New(Options{
		Dir:    dir,
		Prefix: "errrot-",
		OnError: func(err error) {
			errMu.Lock()
			defer errMu.Unlock()
			reportedErr = err
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a daily rotation to an invalid file path by setting dir to a nonexistent directory.
	logger.writer.dir = filepath.Join(dir, "non-existent-sub", "nested")
	logger.writer.now = func() time.Time { return time.Now().AddDate(0, 0, 1) }

	logger.Info("觸發跨日輪替")

	// Wait for the asynchronous error report.
	time.Sleep(50 * time.Millisecond)

	errMu.Lock()
	gotErr := reportedErr
	errMu.Unlock()

	if gotErr == nil {
		t.Fatal("跨日輪替失敗時應透過 OnError 回報錯誤")
	}
	_ = logger.Close()
}

func TestWriteErrorReportedToOnError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(*Logger) error
	}{
		{name: "Output", write: func(logger *Logger) error {
			return logger.Output(1, "寫入失敗")
		}},
		{name: "InfoContext", write: func(logger *Logger) error {
			logger.InfoContext(context.Background(), "寫入失敗")
			return nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reported := make(chan error, 1)
			logger, err := New(Options{
				Dir: t.TempDir(), Prefix: "write-",
				OnError: func(err error) { reported <- err },
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := logger.writer.file.Close(); err != nil {
				t.Fatal(err)
			}
			writeErr := tc.write(logger)
			if tc.name == "Output" && !errors.Is(writeErr, os.ErrClosed) {
				t.Fatalf("Output 應回傳檔案寫入錯誤：%v", writeErr)
			}
			select {
			case reportedErr := <-reported:
				if !errors.Is(reportedErr, os.ErrClosed) || !strings.Contains(reportedErr.Error(), "write log file") {
					t.Fatalf("OnError 應收到帶有檔案資訊的寫入錯誤：%v", reportedErr)
				}
			case <-time.After(time.Second):
				t.Fatal("OnError 未收到檔案寫入錯誤")
			}
			_ = logger.Close()
		})
	}
}
