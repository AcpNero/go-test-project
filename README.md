# Go Test Project

這是一個用於學習和測試 Go 語言的示例專案。

## 專案結構

```
test-project/
├── main.go                 # 主程式入口
├── calculator/             # 計算器模組
│   ├── calculator.go       # 計算器功能實現
│   └── calculator_test.go  # 計算器測試
├── utils/                  # 工具函數模組
│   ├── utils.go           # 工具函數實現
│   └── utils_test.go      # 工具函數測試
├── main_test.go           # 主程式測試
├── go.mod                 # Go 模組定義
└── README.md              # 專案說明
```

## 功能介紹

### 計算器模組 (calculator)
- `Add(a, b int) int` - 加法
- `Subtract(a, b int) int` - 減法
- `Multiply(a, b int) int` - 乘法
- `Divide(a, b int) int` - 除法（避免除零錯誤）

### 工具函數模組 (utils)
- `Greet(name string) string` - 生成問候語
- `ReverseString(s string) string` - 反轉字串
- `IsEven(n int) bool` - 判斷數字是否為偶數
- `CapitalizeWords(s string) string` - 將單詞首字母大寫

## 如何運行

### 1. 運行主程式
```bash
go run main.go
```

### 2. 運行所有測試
```bash
go test ./...
```

### 3. 運行特定包的測試
```bash
go test ./calculator
go test ./utils
```

### 4. 運行測試並顯示覆蓋率
```bash
go test -cover ./...
```

### 5. 運行基準測試
```bash
go test -bench=. ./...
```

### 6. 運行測試並生成詳細報告
```bash
go test -v ./...
```

## 測試說明

本專案包含了完整的測試套件，包括：

- **單元測試**: 測試每個函數的各種輸入情況
- **邊界測試**: 測試邊界值和特殊情況
- **基準測試**: 測試函數的性能表現
- **表驅動測試**: 使用表格驅動的方式組織測試用例

## 學習重點

這個專案展示了以下 Go 語言特性：

1. **模組系統**: 使用 `go mod` 管理依賴
2. **包結構**: 如何組織代碼到不同的包中
3. **測試**: Go 的測試框架和最佳實踐
4. **函數設計**: 簡單、可測試的函數設計
5. **錯誤處理**: 如何處理邊界情況（如除零）

## 擴展建議

你可以嘗試以下擴展：

1. 添加更多數學運算功能
2. 實現更複雜的字串處理函數
3. 添加命令行參數支持
4. 實現日誌記錄功能
5. 添加配置文件支持

## 需求

- Go 1.19 或更高版本
