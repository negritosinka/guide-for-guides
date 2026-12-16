package auth

import "log"

// deliver отправляет письмо. Если отправка не настроена (локальная разработка),
// ссылка печатается в лог. Когда отправка настроена, ссылки в лог не попадают:
// по такой ссылке можно войти в чужой аккаунт.
func (h *Handler) deliver(to string, subject string, body string, link string) {
	if h.Mailer == nil || !h.Mailer.Enabled() {
		log.Println("ПИСЬМО (отправка не настроена) для", to, ":", link)
		return
	}

	err := h.Mailer.Send(to, subject, body)
	if err != nil {
		log.Println("ошибка отправки письма:", err)
	}
}

// verifyText это текст письма с подтверждением e-pasta
func verifyText(link string) string {
	return "Sveiki!\n\n" +
		"Lai apstiprinātu savu e-pasta adresi vietnē Guide for Guides, atveriet šo saiti (derīga 24 stundas):\n\n" +
		link + "\n\n" +
		"Ja jūs nereģistrējāties, vienkārši ignorējiet šo vēstuli.\n"
}

// resetText это текст письма со сменой пароля
func resetText(link string) string {
	return "Sveiki!\n\n" +
		"Lai nomainītu paroli vietnē Guide for Guides, atveriet šo saiti (derīga 1 stundu):\n\n" +
		link + "\n\n" +
		"Ja jūs nepieprasījāt paroles maiņu, ignorējiet šo vēstuli. Jūsu parole nav mainīta.\n"
}
