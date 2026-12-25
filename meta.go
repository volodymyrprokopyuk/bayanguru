package bayanguru

const (
  // Arrangement type (art)
  Arrangement = "arr"
  Interpretation = "ipr"
  Harmonization = "hrm"
  // License (lcs)
  Copyleft = "cpl"
  Copyright = "cpr"
  // Origin (org)
  Ukraine = "ukr"
  Russia = "rus"
  Belarus = "blr"
  Hungary = "hun"
  Moldova = "mda"
  Poland = "pol"
  Czechia = "cze"
  Slovakia = "svk"
  Slovenia = "svn"
  Latvia = "lva"
  Lithuania = "ltu"
  Estonia = "est"
  Austria = "aut"
  Germany = "deu"
  Denmark = "dnk"
  France = "fra"
  Sweden = "swe"
  // Style (sty)
  Folk = "flk"
  Custom = "cus"
  Classical = "cls"
  // Genre (gnr)
  Song = "sng"
  Child = "chd"
  Lullaby = "lul"
  Vesnianka = "ves"
  Koliadka = "kol"
  Pryspivka = "pry"
  Romance = "rmc"
  Military = "mil"
  Dance = "dnc"
  Polka = "plk"
  Mazurka = "mzr"
  Quadrille = "qdr"
  Menuet = "men"
  Kozachok = "koz"
  Gopak = "gop"
  Valse = "vls"
  Tango = "tng"
  March = "mrc"
  PieceGenre = "pie"
  Prelude = "pre"
  Invention = "inv"
  Canon = "can"
  Gypsy = "gyp"
  Study = "stu"
  // Form (frm)
  Melody = "mel"
  Variations = "var"
  Scale = "scl"
  Sequence = "seq"
  Chromatic = "cro"
  Arpeggio = "arp"
  LongArpeggio = "lng"
  ShortArpeggio = "srt"
  BrokenArpeggio = "brk"
  Interval2 = "in2"
  Interval3 = "in3"
  Interval4 = "in4"
  Interval5 = "in5"
  Interval6 = "in6"
  Interval7 = "in7"
  Interval8 = "in8"
  Chord5 = "cr5"
  Chord7 = "cr7"
  Voice2 = "vo2"
  Voice3 = "vo3"
  Tuplet3 = "tu3"
  Tuplet5 = "tu5"
  Tuplet6 = "tu6"
  Syncopation = "syn"
  Dot = "dot"
  Repetition = "rep"
  Tremolo = "tre"
  Acciaccatura = "acc"
  Mordent = "mor"
  Grupetto = "gru"
  Trill = "tri"
  Glissando = "gli"
  Cadenza = "cad"
  Finget1 = "fi1"
  Finget5 = "fi5"
  Jump = "jmp"
  // Bass (bss)
  FreeBass = "frb"
  PureBass = "pub"
  StradellaBass = "stb"
  // Level (lvl)
  ElementaryA = "ela"
  ElementaryB = "elb"
  ElementaryC = "elc"
  IntermediateA = "ina"
  IntermediateB = "inb"
  IntermediateC = "inc"
  ProficientA = "pra"
  ProficientB = "prb"
  ProficientC = "prc"
  VirtuosoA = "via"
  VirtuosoB = "vib"
  VirtuosoC = "vic"
  // Ensemble (ens)
  Solo = "sol"
  Duo = "duo"
  Vocal1 = "vc1"
  Vocal2 = "vc2"
  Lyrics = "lyr"
  None = "none" // No lyrics
)

var pieceSub = map[string]string{
  // Piece subtitle (sub)
  "ukrfs": "Українська народна пісня",
  "ukrfsvar": "Варіації на тему української народної пісні",
  "ukrfd": "Український народний танець",
  "rusfs": "Російська народна пісня",
  "rusfsvar": "Варіації на тему російської народної пісні",
  "rusfd": "Російський народний танець",
  "blrfs": "Білоруська народна пісня",
  "blrfd": "Білоруський народний танець",
  "hunfs": "Угорська народна пісня",
  "hunfd": "Угорський народний танець",
  "mdafs": "Молдавська народна пісня",
  "mdafd": "Молдавський народний танець",
  "roufs": "Румуньска народна пісня",
  "roufd": "Румунський народний танець",
  "polfs": "Польська народна пісня",
  "polfd": "Польський народний танець",
  "czefs": "Чеська народна пісня",
  "czefd": "Чеський народний танець",
  Study: "Етюд",
}

var pieceArt = map[string]string{
  // Piece arrangement type (art)
  Arrangement: "Обр. ", // Обробка = arrangement (default)
  Interpretation: "Пер. ", // Переклад = interpretation
  Harmonization: "Гарм. ", // Гармонізація = harmonization
}

var pieceDesc = map[string]string{
  // Origin (org)
  Ukraine: "Укр.",
  Russia: "Рос.",
  Belarus: "Біл.",
  Hungary: "Угор.",
  Moldova: "Мол.",
  Poland: "Пол.",
  Czechia: "Чес.",
  Slovakia: "Слов.",
  Slovenia: "Слов.",
  Latvia: "Лат.",
  Lithuania: "Лит.",
  Estonia: "Ест.",
  Austria: "Авст.",
  Germany: "Нім.",
  Denmark: "Дац.",
  France: "Фран.",
  Sweden: "Швед.",
  // Style (sty)
  Folk: "нар.",
  Custom: "авт.",
  Classical: "клас.",
  // Genre (gnr)
  Song: "пісня.",
  Child: "дитяча пісня.",
  Lullaby: "колискова.",
  Vesnianka: "веснянка.",
  Koliadka: "колядка.",
  Pryspivka: "приспівка.",
  Romance: "романс.",
  Military: "віськ. пісня.",
  Dance: "танець.",
  Polka: "полька.",
  Mazurka: "мазурка.",
  Quadrille: "кадриль.",
  Menuet: "менует.",
  Kozachok: "козачок.",
  Gopak: "гопак.",
  Valse: "вальс.",
  Tango: "танго.",
  March: "марш.",
  PieceGenre: "п'єса.",
  Prelude: "прелюдія.",
  Invention: "інвенція.",
  Canon: "санон.",
  Gypsy: "циг. п'єса.",
  Study: "етюд.",
  // Bass (bss)
  FreeBass: "Виборна система.",
  PureBass: "Чистий бас.",
  StradellaBass: "Готовий акорд.",
  // Level (lvl)
  ElementaryA: "Рівень простий A",
  ElementaryB: "Рівень простий B",
  ElementaryC: "Рівень простий C",
  IntermediateA: "Рівень середній A",
  IntermediateB: "Рівень середній B",
  IntermediateC: "Рівень середній C",
  ProficientA: "Рівень складний A",
  ProficientB: "Рівень складний B",
  ProficientC: "Рівень складний C",
  VirtuosoA: "Рівень віртуозний A",
  VirtuosoB: "Рівень віртуозний B",
  VirtuosoC: "Рівень віртуозний C",
}
