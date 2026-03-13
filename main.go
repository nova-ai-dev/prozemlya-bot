package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

const (
	defaultGeoJSONDir = "../output/geojson"
)

var cadastralNumberPattern = regexp.MustCompile(`^\d{2}:\d{2}:\d{6,8}:\d+$`)

func main() {
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		log.Fatal("переменная окружения TELEGRAM_BOT_TOKEN не задана")
	}

	geojsonDir := strings.TrimSpace(os.Getenv("GEOJSON_DIR"))
	if geojsonDir == "" {
		geojsonDir = defaultGeoJSONDir
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false
	log.Printf("Авторизован как %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := bot.GetUpdatesChan(u)
	if err != nil {
		log.Panic(err)
	}

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		text := strings.TrimSpace(update.Message.Text)

		switch {
		case strings.HasPrefix(text, "/start"):
			sendMainMenu(bot, chatID)
		case strings.HasPrefix(text, "/help"):
			sendUsageInstruction(bot, chatID)
		case strings.HasPrefix(text, "/status"):
			sendStatus(bot, chatID, geojsonDir)
		case strings.HasPrefix(text, "/partners"):
			sendPartnersReview(bot, chatID)
		default:
			handleMessage(bot, chatID, text, geojsonDir)
		}
	}
}

func sendMainMenu(bot *tgbotapi.BotAPI, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, `✅ Добро пожаловать в ПРОЗЕМЛЯ!

Выберите раздел или используйте команды:
/help — инструкция
/status — что готово
/partners — обзор партнеров`)
	msg.ReplyMarkup = mainKeyboard()
	_, _ = bot.Send(msg)
}

func handleMessage(bot *tgbotapi.BotAPI, chatID int64, text, geojsonDir string) {
	switch text {
	case "📍 Участок по кадастру":
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `Введите кадастровый номер в формате 00:00:0000000:000`))
	case "🧠 Рекомендации":
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `• Проверь категорию земли
• Убедись в наличии подъезда
• Изучи зону с особыми условиями
• Сверь ВРИ с планируемым сценарием использования`))
	case "📜 Закон и право":
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `ЗК РФ, ст. 39.1:
Право на участок появляется через торги или в особых случаях.`))
	case "📰 Статьи":
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `Скоро добавим подборку материалов:
• Как выбрать участок
• Что нельзя покупать в 2025
• Чек-лист перед покупкой`))
	case "📬 Обратная связь":
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `Напишите нам: @prozemlya_support`))
	default:
		sendGeoJSONByCadastral(bot, chatID, text, geojsonDir)
	}
}

func sendGeoJSONByCadastral(bot *tgbotapi.BotAPI, chatID int64, cadastralNumber, geojsonDir string) {
	if !cadastralNumberPattern.MatchString(cadastralNumber) {
		_, _ = bot.Send(tgbotapi.NewMessage(chatID, `⚠️ Неизвестная команда.
Нажми /start для меню или /help для инструкции.`))
		return
	}

	fileName := fmt.Sprintf("%s.geojson", strings.ReplaceAll(cadastralNumber, ":", "_"))
	filePath := filepath.Join(geojsonDir, fileName)

	if _, err := os.Stat(filePath); err == nil {
		doc := tgbotapi.NewDocumentUpload(chatID, filePath)
		doc.Caption = "📎 Геоданные по участку"
		_, _ = bot.Send(doc)
		return
	}

	_, _ = bot.Send(tgbotapi.NewMessage(chatID, `❌ Файл .geojson не найден.
Возможно, участок ещё не обработан.`))
}

func sendUsageInstruction(bot *tgbotapi.BotAPI, chatID int64) {
	text := `📘 Инструкция по применению

1) Нажмите /start.
2) Выберите «📍 Участок по кадастру».
3) Введите номер в формате 23:37:0602003:5167.
4) Бот пришлёт .geojson, если данные есть.

Дополнительно:
• /status — что уже готово
• /partners — как делают похожие сервисы
• GEOJSON_DIR — путь к папке с файлами`
	_, _ = bot.Send(tgbotapi.NewMessage(chatID, text))
}

func sendStatus(bot *tgbotapi.BotAPI, chatID int64, geojsonDir string) {
	text := fmt.Sprintf(`🛠 Что уже готово

• Меню и быстрые кнопки
• Поиск файла по кадастровому номеру
• Отправка .geojson в чат
• Базовые рекомендации и правовой блок
• Конфигурация через переменные окружения

Текущий каталог geojson: %s`, geojsonDir)
	_, _ = bot.Send(tgbotapi.NewMessage(chatID, text))
}

func sendPartnersReview(bot *tgbotapi.BotAPI, chatID int64) {
	text := `🤝 Что делают партнерские/смежные сервисы

1) Публичная кадастровая карта:
   • быстрый просмотр границ и слоёв
2) Агрегаторы недвижимости:
   • фильтры и сравнение участков
3) Юр. сервисы:
   • чек-листы рисков и шаблоны документов

Что добавить в ПРОЗЕМЛЯ (обновление):
• предпросмотр участка на карте
• оценка рисков по чек-листу
• карточка участка в PDF`
	_, _ = bot.Send(tgbotapi.NewMessage(chatID, text))
}

func mainKeyboard() tgbotapi.ReplyKeyboardMarkup {
	keyboard := tgbotapi.NewReplyKeyboard(
		[]tgbotapi.KeyboardButton{
			tgbotapi.NewKeyboardButton("📍 Участок по кадастру"),
			tgbotapi.NewKeyboardButton("🧠 Рекомендации"),
		},
		[]tgbotapi.KeyboardButton{
			tgbotapi.NewKeyboardButton("📜 Закон и право"),
			tgbotapi.NewKeyboardButton("📰 Статьи"),
		},
		[]tgbotapi.KeyboardButton{
			tgbotapi.NewKeyboardButton("📬 Обратная связь"),
		},
	)
	keyboard.OneTimeKeyboard = false
	keyboard.ResizeKeyboard = true
	return keyboard
}
