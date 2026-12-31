package lik

// Сериализация дописывает результат в общий буфер: при склейке строк
// (text += ...) время росло бы квадратично от размера структуры

// appendItem дописывает элемент в формате itf (ITF_JSON или ITF_JAVASCRIPT)
func appendItem(buf []byte, item Itemer, itf int) []byte {
	switch it := item.(type) {
	case *DItemList:
		buf = append(buf, '[')
		for n, val := range it.Val {
			if n > 0 {
				buf = append(buf, ',')
			}
			buf = appendItem(buf, val, itf)
		}
		return append(buf, ']')
	case *DItemSet:
		buf = append(buf, '{')
		isFirst := true
		for _, set := range it.Val {
			if set.Key == "" || set.Val == nil {
				continue
			}
			if !isFirst {
				buf = append(buf, ',')
			}
			isFirst = false
			if itf == ITF_JSON {
				buf = appendQuotes(buf, set.Key)
			} else {
				buf = append(buf, set.Key...)
			}
			buf = append(buf, ':')
			buf = appendItem(buf, set.Val, itf)
		}
		return append(buf, '}')
	case *DItemString:
		return appendQuotes(buf, it.Val)
	}
	return append(buf, item.serializeAs(itf)...)
}

// appendSorted дописывает элемент в JSON с упорядоченными ключами. Порядок элементов
// списков сохраняется: в JSON он значим
func appendSorted(buf []byte, item Itemer) []byte {
	switch it := item.(type) {
	case *DItemList:
		buf = append(buf, '[')
		for n, val := range it.Val {
			if n > 0 {
				buf = append(buf, ',')
			}
			buf = appendSorted(buf, val)
		}
		return append(buf, ']')
	case *DItemSet:
		buf = append(buf, '{')
		isFirst := true
		for _, key := range it.SortKeys() {
			val := it.GetItem(key)
			if key == "" || val == nil {
				continue
			}
			if !isFirst {
				buf = append(buf, ',')
			}
			isFirst = false
			buf = appendQuotes(buf, key)
			buf = append(buf, ':')
			buf = appendSorted(buf, val)
		}
		return append(buf, '}')
	}
	return append(buf, item.SortSerialize()...)
}

// appendFormat дописывает элемент в JSON с переносами строк и отступом prefix
func appendFormat(buf []byte, item Itemer, prefix string) []byte {
	switch it := item.(type) {
	case *DItemList:
		buf = append(buf, '[')
		if len(it.Val) > 0 {
			for n, val := range it.Val {
				if n > 0 {
					buf = append(buf, ',')
				}
				buf = appendLine(buf, prefix+"  ")
				buf = appendFormat(buf, val, prefix+"  ")
			}
			buf = appendLine(buf, prefix)
		}
		return append(buf, ']')
	case *DItemSet:
		buf = append(buf, '{')
		if len(it.Val) > 0 {
			isFirst := true
			for _, set := range it.Val {
				if set.Key == "" || set.Val == nil {
					continue
				}
				if !isFirst {
					buf = append(buf, ',')
				}
				isFirst = false
				buf = appendLine(buf, prefix+"  ")
				buf = appendQuotes(buf, set.Key)
				buf = append(buf, ':')
				buf = appendFormat(buf, set.Val, prefix+"  ")
			}
			buf = appendLine(buf, prefix)
		}
		return append(buf, '}')
	}
	return append(buf, item.Format(prefix)...)
}

func appendLine(buf []byte, prefix string) []byte {
	buf = append(buf, '\n')
	return append(buf, prefix...)
}

const hexDigits = "0123456789abcdef"

// appendQuotes дописывает строку JSON в кавычках. Управляющие символы
// экранируются все: без этого JSON некорректен
func appendQuotes(buf []byte, str string) []byte {
	buf = append(buf, '"')
	start := 0
	for n := 0; n < len(str); n++ {
		ch := str[n]
		if ch >= 0x20 && ch != '"' && ch != '\\' {
			continue
		}
		buf = append(buf, str[start:n]...)
		start = n + 1
		switch ch {
		case '"', '\\':
			buf = append(buf, '\\', ch)
		case '\n':
			buf = append(buf, '\\', 'n')
		case '\r':
			buf = append(buf, '\\', 'r')
		case '\t':
			buf = append(buf, '\\', 't')
		default:
			buf = append(buf, '\\', 'u', '0', '0', hexDigits[ch>>4], hexDigits[ch&15])
		}
	}
	buf = append(buf, str[start:]...)
	return append(buf, '"')
}
