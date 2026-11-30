package service

import (
	"fmt"
	"log"
	"strings"
	"time"

	"bot_be/internal/config"
	"bot_be/internal/model"
	"bot_be/internal/provider"

	"gorm.io/gorm"
)

type BotService struct {
	Config *config.Config
	Sheets *provider.SheetsProvider
	DB     *gorm.DB
}

func NewBotService(cfg *config.Config, sheetsProvider *provider.SheetsProvider, db *gorm.DB) *BotService {
	return &BotService{
		Config: cfg,
		Sheets: sheetsProvider,
		DB:     db,
	}
}

// HandleIncomingMessage memproses pesan masuk dari WhatsApp, mengeksekusi bot command jika ada, dan menyinkronkan ke Sheets
func (s *BotService) HandleIncomingMessage(sender string, message string) error {
	log.Printf("Memproses pesan dari %s: %s", sender, message)

	// Simpan ke Database lokal sebagai ActivityLog
	activity := model.ActivityLog{
		Type:        "INCOMING_MSG",
		Sender:      sender,
		Description: message,
	}
	if err := s.DB.Create(&activity).Error; err != nil {
		log.Printf("Gagal menyimpan activity log ke database: %v\n", err)
	}

	// Eksekusi bot command jika pesan merupakan perintah
	s.handleBotCommand(sender, message)

	// Simpan ke Google Sheets jika provider dan spreadsheet_id terkonfigurasi
	if s.Sheets != nil {
		var appConfig model.AppConfig
		if err := s.DB.Where("key = ?", "spreadsheet_id").First(&appConfig).Error; err == nil && appConfig.Value != "" {
			currentTime := time.Now().Format("2006-01-02 15:04:05")
			rowData := []interface{}{currentTime, sender, message}

			if err := s.Sheets.AppendData(appConfig.Value, "Sheet1!A:C", rowData); err != nil {
				log.Printf("Gagal menulis ke Sheets: %v\n", err)
			} else {
				log.Println("Pesan berhasil dicatat ke Google Sheets!")
			}
		}
	}

	return nil
}

// handleBotCommand memproses pesan perintah bot (seperti /help, /ping, /menu, /produk, /info)
func (s *BotService) handleBotCommand(sender string, message string) bool {
	cleanMsg := strings.TrimSpace(message)
	if cleanMsg == "" || sender == "Admin" {
		return false
	}

	// Ambil kata pertama sebagai command
	parts := strings.Fields(cleanMsg)
	if len(parts) == 0 {
		return false
	}
	cmd := strings.ToLower(parts[0])

	var replyText string

	switch cmd {
	case "/ping", "!ping":
		replyText = fmt.Sprintf("🏓 *PONG!*\n\nSistem WhatsApp Bot aktif dan siap melayani.\n⏱ *Waktu Server*: %s", time.Now().Format("02-01-2006 15:04:05"))

	case "/help", "!help", "/menu", "!menu", "/bantuan", "!bantuan":
		replyText = "🤖 *Daftar Perintah WhatsApp Bot* 🤖\n\n" +
			"Berikut perintah yang dapat Anda gunakan:\n" +
			"• */ping* - Cek status koneksi server bot\n" +
			"• */menu* - Menampilkan daftar perintah ini\n" +
			"• */produk* - Menampilkan katalog produk terbaru\n" +
			"• */info* - Info operasional toko & layanan pelanggan\n\n" +
			"_Silakan ketik salah satu perintah di atas._"

	case "/info", "!info":
		replyText = "ℹ️ *Informasi Layanan Toko*\n\n" +
			"🕒 *Jam Operasional*: 08:00 - 21:00 WIB\n" +
			"📦 *Pengiriman*: Seluruh wilayah Indonesia\n" +
			"💬 Jika Anda memiliki pertanyaan atau kendala, silakan tinggalkan pesan dan tim admin kami akan segera membantu Anda."

	case "/produk", "!produk", "/katalog", "!katalog":
		var products []model.Product
		err := s.DB.Where("is_active = ?", true).Order("id desc").Limit(5).Find(&products).Error
		if err != nil || len(products) == 0 {
			replyText = "📦 Belum ada produk aktif yang tersedia saat ini."
		} else {
			replyText = "🛍️ *Katalog Produk Terbaru*:\n\n"
			for i, p := range products {
				replyText += fmt.Sprintf("%d. *%s*\n   💰 Harga: Rp %.0f | Stok: %d\n", i+1, p.Title, p.Price, p.Stock)
			}
			replyText += "\n_Ketik nama produk atau hubungi admin kami untuk detail pemesanan._"
		}

	default:
		// Jika diawali '/' atau '!' tapi perintah tidak dikenali
		if strings.HasPrefix(cmd, "/") || strings.HasPrefix(cmd, "!") {
			replyText = fmt.Sprintf("❓ Perintah *%s* tidak dikenali.\nKetik */menu* untuk melihat daftar perintah yang tersedia.", cmd)
		} else {
			return false
		}
	}

	// Kirim balasan otomatis via WAHA
	if replyText != "" {
		go func() {
			if err := provider.SendTextMessage(sender, replyText); err != nil {
				log.Printf("[BotCommand] Gagal membalas pesan ke %s: %v\n", sender, err)
			} else {
				log.Printf("[BotCommand] Berhasil membalas perintah %s ke %s\n", cmd, sender)
			}
		}()
		return true
	}

	return false
}

