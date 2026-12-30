package _default

import (
	"net/url"
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/config"
)

type DefaultHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *DefaultHandler {
	return &DefaultHandler{
		apiClient: apiClient,
	}
}

func (h *DefaultHandler) Default(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	_, err := ctx.Bot().SendMessage(ctx, tu.Message(
		tu.ID(update.Message.Chat.ID),
		loc.Text("unknown_command"),
	),
	)

	return err
}

func (h *DefaultHandler) Start(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	if err := h.apiClient.CreateUser(*update.Message.From); err != nil {
		return err
	}

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("start"))
	msg.ReplyMarkup = keyboards.StartKeyboard(loc, loc.Text("channel_link"))
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) Contacts(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	txt := loc.Template("contacts", map[string]any{
		"Email":    loc.Text("contact_email"),
		"Telegram": loc.Text("contact_telegram"),
	})
	msg := tu.Message(tu.ID(update.Message.Chat.ID), txt)
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) PrivacyPolicy(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("privacy_policy"))
	msg.ParseMode = "HTML"
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) UserAgreement(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("user_agreement_1"))
	msg.ParseMode = "HTML"
	_, err := ctx.Bot().SendMessage(ctx, msg)
	if err != nil {
		return err
	}

	msg = tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("user_agreement_2"))
	msg.ParseMode = "HTML"
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) RefundPolicy(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("refund_policy"))
	msg.ParseMode = "HTML"
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) AcceptMessage(ctx *th.Context, update telego.Update) error {
	var user *telego.User
	var chatID int64

	switch {
	case update.Message != nil && update.Message.From != nil:
		user = update.Message.From
		chatID = update.Message.Chat.ID
	case update.CallbackQuery != nil && update.CallbackQuery.Message != nil:
		user = &update.CallbackQuery.From
		chatID = update.CallbackQuery.Message.GetChat().ID
	default:
		return nil
	}

	loc := locales.Get(user.LanguageCode)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if cfg.TelegramBot.AcceptMessages {
		return ctx.Next(update)
	}

	if query := update.CallbackQuery; query != nil {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
		}); err != nil {
			return err
		}
	}

	msg := tu.Message(tu.ID(chatID), loc.Text("not_accepting_messages"))
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) RequireSubscription(ctx *th.Context, update telego.Update) error {
	var user *telego.User
	var chatID int64

	switch {
	case update.Message != nil && update.Message.From != nil:
		user = update.Message.From
		chatID = update.Message.Chat.ID
	case update.CallbackQuery != nil && update.CallbackQuery.Message != nil:
		user = &update.CallbackQuery.From
		chatID = update.CallbackQuery.Message.GetChat().ID
	default:
		return nil
	}

	loc := locales.Get(user.LanguageCode)

	if err := h.apiClient.CreateUser(*update.Message.From); err != nil {
		return err
	}

	subscribed, err := isSubscribed(ctx, user.ID, loc.Text("channel_link"))
	if err != nil {
		return err
	}

	if subscribed {
		return ctx.Next(update)
	}

	if query := update.CallbackQuery; query != nil {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
		}); err != nil {
			return err
		}
	}

	msg := tu.Message(tu.ID(chatID), loc.Text("start"))
	msg.ReplyMarkup = keyboards.StartKeyboard(loc, loc.Text("channel_link"))
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *DefaultHandler) ProceedSubscription(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)

	subscribed, err := isSubscribed(ctx, query.From.ID, loc.Text("channel_link"))
	if err != nil {
		return err
	}

	if subscribed {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
		}); err != nil {
			return err
		}

		msg := tu.Message(tu.ID(query.Message.GetChat().ID), loc.Text("welcome"))
		msg.ReplyMarkup = keyboards.DefaultKeyboard(loc)
		_, err = ctx.Bot().SendMessage(ctx, msg)

		return err
	} else {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
			Text:            loc.Text("not_subscribed"),
		}); err != nil {
			return err
		}
	}

	return nil
}

func isSubscribed(ctx *th.Context, userID int64, link string) (bool, error) {
	u, err := url.Parse(link)
	if err != nil {
		return false, err
	}

	member, err := ctx.Bot().GetChatMember(ctx, &telego.GetChatMemberParams{
		ChatID: telego.ChatID{Username: "@" + strings.TrimPrefix(u.Path, "/")},
		UserID: userID,
	})
	if err != nil {
		return false, err
	}

	switch member.MemberStatus() {
	case telego.MemberStatusCreator,
		telego.MemberStatusAdministrator,
		telego.MemberStatusMember:
		return true, nil
	}

	return false, nil
}
