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
  Pryspivky = "pry"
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
  // Bass (bss)
  FreeBass = "frb"
  PureBass = "pub"
  StradellaBass = "stb"
  // Ensemble (ens)
  Solo = "sol"
  Duo = "duo"
  Voice1 = "vc1"
  Voice2 = "vc2"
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
  "svkfs": "Словацька народна пісня",
  "svkfd": "Словацький народний танець",
  "stu": "Етюд",
  // Piece arrangement type (art)
  Arrangement: "Обр. ", // Обробка = arrangement (default)
  Interpretation: "Пер. ", // Переклад = interpretation
  Harmonization: "Гарм. ", // Гармонізація = harmonization
}

var pieceDesc = map[string]string{
  // Origin
  "ukr": "Укр.",
  "rus": "Рос.",
  "blr": "Біл.",
  "hun": "Угор.",
  "mda": "Мол.",
  "pol": "Пол.",
  "cze": "Чес.",
  "svk": "Слов.",
  "svn": "Слов.",
  "lva": "Лат.",
  "ltu": "Лит.",
  "est": "Ест.",
  "aut": "Авст.",
  "deu": "Нім.",
  "dnk": "Дац.",
  "fra": "Фран.",
  "swe": "Швед.",
  // Style
  "flk": "нар.",
  "cus": "авт.",
  "cls": "клас.",
  // Genre
  "sng": "пісня.",
  "chd": "дитяча пісня.",
  "lul": "колискова.",
  "ves": "веснянка.",
  "kol": "колядка.",
  "pry": "коломийка.",
  "rmc": "романс.",
  "mil": "віськ. пісня.",
  "dnc": "танець.",
  "plk": "полька.",
  "mzr": "мазурка.",
  "qdr": "кадриль.",
  "men": "менует.",
  "koz": "козачок.",
  "gop": "гопак.",
  "vls": "вальс.",
  "tng": "танго.",
  "mrc": "марш.",
  "pie": "п'єса.",
  "inv": "інвенція.",
  "can": "санон.",
  "pre": "прелюдія.",
  "gyp": "циг. п'єса.",
  "stu": "етюд.",
  // Bass
  FreeBass: "Виборна система.",
  PureBass: "Чистий бас.",
  StradellaBass: "Готовий акорд.",
  // Level
  "ela": "Рівень простий A",
  "elb": "Рівень простий B",
  "elc": "Рівень простий C",
  "ina": "Рівень середній A",
  "inb": "Рівень середній B",
  "inc": "Рівень середній C",
  "pra": "Рівень складний A",
  "prb": "Рівень складний B",
  "prc": "Рівень складний C",
  "via": "Рівень віртуозний A",
  "vib": "Рівень віртуозний B",
  "vic": "Рівень віртуозний C",
}
