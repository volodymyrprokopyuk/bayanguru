{{ define "book" }}
  \header {
    pdftitle = "{{ .Tit }} {{ .Sub }}"
    pdfsubject = \bayanURL
  }
  \paper {
    page-breaking = #ly:optimal-breaking
    ragged-right = ##f
    ragged-last = ##f
    ragged-bottom = ##f
    ragged-last-bottom = ##f

    oddFooterMarkup = \markup \fill-line {
      \null \if \on-last-page \logoURL
      \unless \on-page #1 \fromproperty #'page:page-number-string
    }
    evenFooterMarkup = \markup \fill-line {
      \unless \on-page #2 \fromproperty #'page:page-number-string
      \if \on-last-page \logoURL \null
    }
    tocTitleMarkup = \markup \column {
      \fill-line { \fontsize #4 \bold "Зміст" }
      \vspace #1
    }
    tocSectionMarkup = \markup \column {
      \vspace #0.5
      \line { \fontsize #1 \bold \caps \fromproperty #'toc:text }
      \vspace #0.3
    }
    tocItemMarkup = \markup \fill-line {
      \fill-with-pattern #0.5 #RIGHT .
      \fromproperty #'toc:text \fromproperty #'toc:page
    }
  }
  \book {
    % Book cover
    \bookpart {
      \markup \column {
        \vspace #12
        \fill-line { \fontsize #7 \bold "{{ .Tit }}" }
        \vspace #1
        \fill-line { \fontsize #5 \bold "{{ .Sub }}" }
        \vspace #3
        \fill-line { \logoURL }
      }
      \pageBreak \markup \null
    }
    % Book with sections
    {{ if len .Sections }}
      {{ range $i, $sec := .Sections }}
        \bookpart {
          \markup \column {
            \fill-line { \fontsize #6 \bold \caps "{{ .Tit }}" }
            \vspace #1
          }
          \tocSection "tocSec{{ $i }}" \markup "{{ .Tit }}"
          {{ range .Pieces }}
            \tocItem "tocSec{{ $i }}"."{{ .ID }}" {{ template "pieceTOCItem" . }}
            {{ template "pieceScore" . }}
          {{ end }}
        }
      {{ end }}
    % Book without sections
    {{ else }}
      \bookpart {
        {{ range .Pieces }}
          \tocItem {{ template "pieceTOCItem" . }}
          {{ template "pieceScore" . }}
        {{ end }}
      }
    {{ end }}
    % Book TOC
    \bookpart { \markuplist \table-of-contents }
  }
{{ end }}
