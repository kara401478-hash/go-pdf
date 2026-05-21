# go-pdf 📄

ブラウザで操作できるPDF結合・分割ツールです。完全ローカル動作でデータが外部に送られません。

## 機能

- 📎 **PDF結合** — 複数のPDFをドラッグ&ドロップで1つに結合
- ✂️ **PDF分割** — ページ範囲を指定して抽出、または1ページずつ分割

## 使い方

```bash
git clone https://github.com/yourusername/go-pdf.git
cd go-pdf
go run cmd/main.go
```

ブラウザで `http://localhost:8080` を開く。

## 安全性

- インターネットへの通信は一切行いません
- 動作はすべてブラウザ内で完結します
- PDFデータは外部サーバーに送られません

## ライセンス

MIT
