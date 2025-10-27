# Go 語言學習實踐

這是一個用於學習 Go 語言編程的倉庫。

## 項目結構

```
.
├── main.go                    # 主程序文件
├── 06typeconvert/             # 類型轉換學習
│   ├── 01numtonum/           # 數值類型轉換
│   │   └── main.go
│   ├── 02otherstostring/     # 其他類型轉字符串
│   │   └── main.go
│   └── 03stringtoothers/     # 字符串轉其他類型
│       └── main.go
├── .gitignore                # Git 忽略文件
└── README.md                 # 項目說明文件
```

## 學習進度

### 基礎語法
- [x] Hello World 程序
- [x] 類型轉換
  - [x] 數值類型之間的轉換（int8, int16, float64 等）
  - [x] 其他類型轉換為字符串（fmt.Sprintf, strconv.Format）
  - [x] 字符串轉換為其他類型（strconv.ParseInt, strconv.ParseFloat）
- [ ] 變量聲明和初始化
- [ ] 數據類型
- [ ] 控制流程（if/else, for, switch）
- [ ] 函數定義和調用
- [ ] 數組和切片
- [ ] 結構體和方法
- [ ] 接口
- [ ] 錯誤處理
- [ ] 並發編程（goroutines 和 channels）

### 進階主題
- [ ] 包管理（go mod）
- [ ] 測試編寫
- [ ] 性能優化
- [ ] Web 開發
- [ ] 數據庫操作
- [ ] 微服務架構

## 如何運行

確保您的系統已安裝 Go 語言環境，然後執行：

```bash
# 運行主程序
go run main.go

# 運行類型轉換示例
go run 06typeconvert/01numtonum/main.go
go run 06typeconvert/02otherstostring/main.go
go run 06typeconvert/03stringtoothers/main.go
```

## 學習資源

- [Go 官方文檔](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go.html)

## 作者

Antelope693
