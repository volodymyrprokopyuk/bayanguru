{{ define "rightHand" }}
\relative {
  \tempo Allegretto
  \clef treble
  \key c \major
  \time 3/4
  \partial 4 { r4\f | }
  <g'=' c>2 a4 | <g c>2 r4 | <g c>4 4 <a d> | <g c> r r |
  \duo { a'='2 b4 | g=' } { e'='2.~ | e='4 } r4 r |
  \duo { e'='2 d4 | e='2 \bar "|." } { c'='2.~ | c='2 } %
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef treble
  \key c \major
  \partial 4 { c'='8-\frBass d | }
  e='4 e f | e2 c8 d | e4 e f | e c d | a2 g4 |
  c='4 c d | a2 g4 | c='2 %
}
{{ end }}
