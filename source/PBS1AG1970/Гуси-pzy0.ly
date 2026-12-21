{{ define "rh1" }}
  {{ .a }} a8 c | b a g='4 |
{{ end }}

{{ define "rh2" }}
  {{ .a }} \duo { a'='8 c='' | } { fis'='4 | } | <g b>8 <fis a> <e=' g>4 |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Andantino
  \clef treble
  \key g \major
  \time 2/4
  {{ template "rh1" (w `b'='4\p`) }}
  {{ template "rh1" (w `b='4`) }}
  \rep 2 { e='4 fis8 fis | g g g='4 | }
  {{ template "rh2" (w `<g=' b>4\mf`) }}
  {{ template "rh2" (w `<g=' b>4`) }}
  e='4\< <dis fis>8 8 | <d g>8 8 \af 4\! 4 |
  <cis=' e>8\> 8 <c fis>8 8 | <b= g'>8 8 \af 4\! 4\p \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key g \major
  g=2-\frBass | fis4 e | d e | fis g | c, d | e2 |
  c=4 a | g2 | e'~ | e | dis | d4 cis | c2 | b | bes4 a | g g=, |
}
{{ end }}
