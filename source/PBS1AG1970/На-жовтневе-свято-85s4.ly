{{ define "rightHand" }}
\relative {
  \tempo Moderato
  \clef treble
  \key c \major
  \time 4/4
  c'='4 d c c | e f g2 | a4 g f a | g2 g |
  c,='4 d c c | e f g2 | e4 g f d | c2 c=' \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key c \major
  c=4-\stBass cM! cM cM | c cM! cM cM | f, fM! g gM! |
  \rep 3 { c=4 cM! cM cM | } | g gM! gM gM | c= cM! cM2 |
}
{{ end }}
