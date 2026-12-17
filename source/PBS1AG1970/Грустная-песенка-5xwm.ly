{{ define "lh1" }}
  {{ .a }} am! am am | a d@m! a=,4 am! |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Andante
  \clef treble
  \key a \minor
  \time 4/4
  a'='4(\p\< c e e8 \af 8\! a | <b, f'>4\> d \af 2\! <c e>2) |
  a='4(\< a8 c e4 e8 \af 8\! a |
  \duo { f''=''8[ e=''] } { b'='4 } d,4\> \af 2\! <c e>2) |
  <f,=' d'>4(\< b <gis e'> \af 4\! e' | <c, e a>2 2) |
  f='4(\> d e \af 4\! e | <c=' e a>1) \fermata \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key a \minor
  {{ template "lh1" (w `a,=,4-\stBass`) }}
  {{ template "lh1" (w `a=,4`) }}
  d=4 dm! e eM! | a, am! am am | r2 e'4 eM! | a+am!1 \fermata |
}
{{ end }}
