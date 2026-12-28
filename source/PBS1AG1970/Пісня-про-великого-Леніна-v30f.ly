{{ define "rightHand" }}
\relative {
  \tempo Maestoso
  \clef treble
  \key g \major
  \time 4/4
  d''=''4--\mf d-- b( e | d2) b4( g) | a( c b a | g1) |
  e='4( fis g e) | d2( g4 b) | d( a c b | g1) |
  e'=''4--\f e-- c( e | d2) b4( g) | c-- c-- a( c |
  b='1) | e,4(\< g c \af 4\! e | d2) b4( g) | d'(\> a c \af 4\! b |
  g='1)\mf \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key g \major
  g,=,4-\stBass gM! gM gM | g gM! gM gM | a am! d dM! |
  \rep 2 {
    g,=,4 gM! gM gM | c cM! cM cM | g gM! gM gM | d'=4 dM! dM dM |
  }
  g,=,4 gM! gM gM | c cM! cM cM | g gM! gM gM | a am! d dM! |
  g,=,4 gM! gM gM |
}
{{ end }}
