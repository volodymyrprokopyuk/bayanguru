package bayanguru

import (
	"fmt"
)

type style string

const (
  bold  = "1;"
  reset = "\x1b[0m"
)

func rgb(hex uint32, attrs string) style {
  color := fmt.Sprintf(
    "\x1b[%s38;2;%d;%d;%dm",
    attrs, hex >> 16 & 0xff, hex >> 8 & 0xff, hex & 0xff,
  )
  return style(color)
}

func (s style) Sprintf(format string, args ...any) string {
  str := fmt.Sprintf(format, args...)
  return string(s) + str + reset
}

var (
  Red = rgb(0xFF0066, bold).Sprintf
  RedLight = rgb(0xFF5555, "").Sprintf
  Green = rgb(0xCCFF00, bold).Sprintf
  GreenLight = rgb(0x00D4AA, "").Sprintf
  Blue = rgb(0xBBEEFF, bold).Sprintf
  BlueLight = rgb(0x2AD4FF, "").Sprintf
  Yellow = rgb(0xFFD4A2, bold).Sprintf
  YellowLight = rgb(0xFF9955, "").Sprintf
)
