{{ define "rightHand" }}
\relative {
  \tempo "Tempo di valse"
  \clef treble
  \key d \minor
  \time 3/4
  \partial 2 { a'='4(\p bes | }
  a='2 f4 | a2 bes4 | a2 f4) | r\< a( bes) | a2 \af 4\! a4( |
  d=''2) d4( | cis2.~ | cis4) a( bes | a2 e4 | a2 bes4 | a2 e4) |
  r4 e='4( f | a2 g4 | f2 e4 | f2.~ | f4)\f d'4 d | d2 d4( |
  c=''2 bes4 | d2 a4) | r a a | g2( bes4 | a2 g4 | f2.~\f |
  f='4) f\p f | e2( bes'4) | bes2 bes4 | a2( d,4) |
  r4 e='4( f | e2 g4 | f2\p e4 | d2.~ | d='4) r \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key d \minor
  \partial 2 { r4 r | }
  d=4(-\stBass dm!) dm-. | a( d@m!) dm4-. | d_\aSim dm! dm |
  a=,4( d@m!) dm4-. | d dm! dm | f, d@m! dm4 |
  \rep 3 { e'=4 a@7! a74 | a,=,4 a7! a7 | }
  cis=4 a@7! a74 | a a7! a7 | d dm! dm | dm! r r |
  \rep 2 { g,=,4 gm! gm | } | f d@m! dm4 | d' dm! dm |
  e=4 a@7! a74 | cis a@7! a74 | d dm! dm | dm! r r |
  \rep 2 { g,=,4 gm! gm | } \rep 2 { a=,4 d@m! dm4 | }
  \rep 2 { a=,4 a7! a7 | } | d a f=, | d+dm! r %
}
{{ end }}
