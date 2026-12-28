{{ define "piece" }}
  \header {
    pdftitle = "{{ .Tit }}"
    {{ $sep := "" }}
    {{ if and .Com .Arr }}{{ $sep = " " }}{{ end }}
    pdfauthor = "{{ print .Com $sep .UkrArt .Arr }}"
    pdfsubject = \bayanURL
  }
  \paper {
    page-breaking = #ly:optimal-breaking
    ragged-right = ##f
    ragged-last = ##f
    ragged-bottom = ##f
    ragged-last-bottom = ##t

    oddFooterMarkup = \markup \fill-line {
      \null \if \on-last-page \logoURL \fromproperty #'page:page-number-string
    }
    evenFooterMarkup = \markup \fill-line {
      \fromproperty #'page:page-number-string \if \on-last-page \logoURL \null
    }
  }
  {{ template "pieceScore" . }}
{{ end }}
