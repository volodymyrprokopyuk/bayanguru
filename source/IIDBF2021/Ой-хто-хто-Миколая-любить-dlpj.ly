{{ define "rightHand" }}
\relative {
  \tempo "Andante cantabile"
  \clef treble
  \key f \major
  \time 2/4
  \repeat volta 2 {
    <a= c f>4 <c e g> | <c f a>2 | <e g>8 <f a> <e g> <d f> | <c e>4 <a= c f> |
  }
  \repeat volta 2 {
    \rep 2 { <e'=' g>8 <f a> <e g> <d f> | <c e> <d f> <e=' g>4 | }
    <c=' f a>4 a'8( g) | <a, c f>4( <g c e>) | <a= c f>2 |
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key f \major
  f=4-\puBass c | f2 | c | c4 f | \rep 2 { c=4 g | c=2 | }
  f=4 r | f c | f=2 |
}
{{ end }}
