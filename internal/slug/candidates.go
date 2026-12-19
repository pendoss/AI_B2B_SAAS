package slug

import (
	"fmt"
	"iter"
	"strings"
)

// Candidates отдаёт кандидатов адреса витрины по одному, в порядке предпочтения
// (паттерн «Итератор»): название магазина → название-<6 символов sid> →
// название-2 … название-9. Если из названия адрес не получился, вместо него
// shop-<6 символов sid>. Невалидные кандидаты пропускаются.
//
// skip — сколько первых кандидатов пропустить (повтор после гонки за адрес);
// последний кандидат не пропускается никогда. Проверка занятости — забота
// вызывающего: итератор не знает про базу.
func Candidates(name, sellerID string, skip int) iter.Seq[string] {
	return func(yield func(string) bool) {
		short := strings.ToLower(strings.ReplaceAll(sellerID, "-", ""))
		if len(short) > 6 {
			short = short[:6]
		}
		base := From(name)
		if !Valid(base) {
			base = "shop-" + short
		}
		all := []string{base, base + "-" + short}
		for i := 2; i <= 9; i++ {
			all = append(all, fmt.Sprintf("%s-%d", base, i))
		}
		for _, c := range all[min(skip, len(all)-1):] {
			if len(c) > 30 {
				c = strings.TrimRight(c[:30], "-")
			}
			if !Valid(c) {
				continue
			}
			if !yield(c) {
				return
			}
		}
	}
}
