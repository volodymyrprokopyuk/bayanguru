{{ define "lh1" }}
  {{ .a }} cM! f@M! | c=4 cM! cM |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Allegretto
  \clef treble
  \key c \major
  \time 3/4
  \partial 4 { c''=''8\f d | }
  e=''4 e f | e2 c8 d | e4 e f | e c d |
  a='2 g4 | c c d | a2 g4 | c=''2 \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key c \major
  \partial 4 { r4 | }
  {{ template "lh1" (w `c=4-\stBass`) }}
  {{ template "lh1" (w `c=4`) }}
  c=4 f@M! g@M!4 | c4 cM! cM | c f@M! g@M!4 | c+cM!2 %
}
{{ end }}
