{{ define "lh1" }}
  {{ .a }} am! e' e7! | a,=, am! am am |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Allegretto
  \clef treble
  \key a \minor
  \time 4/4
  c''=''4\p a b e, | a a a b | c a b e, | a a a2 |
  g='2 g4 g | a b c2 | c4 a b e, | a a a='2 \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key a \minor
  {{ template "lh1" (w `a,=,4-\stBass`) }}
  {{ template "lh1" (w `a=,4`) }}
  g=,4 gM! gM gM | g gM! c cM! | a am! e' e7! | a,=, am! am2 \bar "|."
}
{{ end }}
