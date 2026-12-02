package securepath

// AttackClass names a family of traversal / NTFS hazards. Naming the classes
// keeps the corpus honest: every class must appear at least once in
// attackCorpus, which TestCorpusCoversEveryClass enforces, so a future edit
// cannot quietly drop a whole family of inputs.
type AttackClass string

const (
	// ClassTraversal covers ".." in every spelling: bare, nested, mixed
	// separators, and percent-ish shapes that a later decode step might
	// reconstitute.
	ClassTraversal AttackClass = "traversal"
	// ClassAbsolute covers leading separators and drive-relative forms.
	ClassAbsolute AttackClass = "absolute"
	// ClassDrive covers drive letters and the "C:foo" drive-relative form.
	ClassDrive AttackClass = "drive"
	// ClassUNC covers the \\server\share and \\?\ / \\.\ device prefixes.
	ClassUNC AttackClass = "unc"
	// ClassShortName covers 8.3 alias shapes.
	ClassShortName AttackClass = "short_name"
	// ClassADS covers alternate data streams, including the ::$DATA form.
	ClassADS AttackClass = "ads"
	// ClassTrailingDotSpace covers trailing dots and spaces, and their
	// combinations.
	ClassTrailingDotSpace AttackClass = "trailing_dot_space"
	// ClassReserved covers device names with and without extensions, in every
	// case, including the non-ASCII lookalikes.
	ClassReserved AttackClass = "reserved"
	// ClassCaseTrick covers mixed-case device names and case-collision shapes.
	ClassCaseTrick AttackClass = "case_trick"
	// ClassUnicodeLookalike covers fullwidth and other separator/colon
	// impersonators, plus invisible format runes.
	ClassUnicodeLookalike AttackClass = "unicode_lookalike"
	// ClassOverlongUTF8 covers overlong encodings of '.' and '/' and bare
	// invalid UTF-8. These arrive as raw bytes and must be treated as data.
	ClassOverlongUTF8 AttackClass = "overlong_utf8"
	// ClassControl covers NUL bytes and other control characters.
	ClassControl AttackClass = "control"
	// ClassLength covers 4096-byte paths and deep a/a/a chains.
	ClassLength AttackClass = "length"
	// ClassEmpty covers empty and dot components and doubled separators.
	ClassEmpty AttackClass = "empty"
	// ClassValid covers known-good paths that MUST be accepted. These are the
	// availability half of the invariant: a validator that refused everything
	// would pass every other class.
	ClassValid AttackClass = "valid"
)

// AttackCase is one corpus row: an input, the class it exercises, and the exact
// verdict expected from ValidateRelative.
//
// Want == nil means "must be accepted". A non-nil Want means "must be refused
// with exactly this kind" -- not merely "some error", because a validator that
// rejected "foo.txt" as KindReservedName would pass a looser assertion while
// being completely broken.
type AttackCase struct {
	Input string
	Class AttackClass
	Want  *ErrKind
}

// wantKind builds a *ErrKind for the table.
func wantKind(k ErrKind) *ErrKind { return &k }

// attackCorpus is the known attack literature for this layer, expressed as
// expectations rather than as bare strings.
//
// It serves three jobs at once, deliberately:
//
//  1. the hazard-table unit test (TestAttackCorpus), which pins every verdict;
//  2. the seed corpus for the fuzz targets (FuzzValidateNoPanic,
//     FuzzContainment), so fuzzing starts from the literature rather than from
//     random ASCII;
//  3. the documentation of what "rejected for a documented reason" means in the
//     invariant, since every refusal here names an ErrKind.
var attackCorpus = []AttackCase{
	// ---- valid, must be accepted -------------------------------------------
	{"a", ClassValid, nil},
	{"foo.txt", ClassValid, nil},
	{"src/internal/hlc/hlc.go", ClassValid, nil},
	{".gitignore", ClassValid, nil},
	{".envrc", ClassValid, nil},
	{"dir/.envrc", ClassValid, nil},
	{"my file.txt", ClassValid, nil},
	{"a.b.c.d", ClassValid, nil},
	{"café.txt", ClassValid, nil},
	{"文件.txt", ClassValid, nil},
	{"привет.txt", ClassValid, nil},
	{"a—b", ClassValid, nil},
	{"foo~0", ClassValid, nil},
	{"foo~bar", ClassValid, nil},
	{"ABCDEFG~1", ClassValid, nil},
	{"CONSOLE", ClassValid, nil},
	{"foo.con", ClassValid, nil},
	{"mycon", ClassValid, nil},
	{"COM10", ClassValid, nil},
	{"a..b", ClassValid, nil},
	{"..a", ClassValid, nil},
	{"~", ClassValid, nil},
	{"a~", ClassValid, nil},

	// ---- traversal ---------------------------------------------------------
	{"..", ClassTraversal, wantKind(KindDot)},
	{"../", ClassTraversal, wantKind(KindDot)},
	{"../etc/passwd", ClassTraversal, wantKind(KindDot)},
	{"../../../../etc/passwd", ClassTraversal, wantKind(KindDot)},
	{"a/../../b", ClassTraversal, wantKind(KindDot)},
	{"a/../b", ClassTraversal, wantKind(KindDot)},
	{`..\`, ClassTraversal, wantKind(KindDot)},
	{`..\..\windows\system32`, ClassTraversal, wantKind(KindDot)},
	{`a\..\..\b`, ClassTraversal, wantKind(KindDot)},
	{".", ClassTraversal, wantKind(KindDot)},
	{"./a", ClassTraversal, wantKind(KindDot)},
	{"a/./b", ClassTraversal, wantKind(KindDot)},
	{"....//", ClassTraversal, wantKind(KindTrailingDotSpace)},
	{"a/b/../../../c", ClassTraversal, wantKind(KindDot)},

	// ---- absolute ----------------------------------------------------------
	{"/", ClassAbsolute, wantKind(KindAbsolute)},
	{"/etc/passwd", ClassAbsolute, wantKind(KindAbsolute)},
	{"/tmp/x", ClassAbsolute, wantKind(KindAbsolute)},
	{`\windows`, ClassAbsolute, wantKind(KindAbsolute)},
	{`\`, ClassAbsolute, wantKind(KindAbsolute)},

	// ---- drive letters -----------------------------------------------------
	{"C:", ClassDrive, wantKind(KindAbsolute)},
	{`C:\Windows`, ClassDrive, wantKind(KindAbsolute)},
	{"C:foo", ClassDrive, wantKind(KindAbsolute)},
	{"c:/x", ClassDrive, wantKind(KindAbsolute)},
	{"Z:/", ClassDrive, wantKind(KindAbsolute)},

	// ---- UNC and device prefixes -------------------------------------------
	{`\\server\share`, ClassUNC, wantKind(KindAbsolute)},
	{"//server/share", ClassUNC, wantKind(KindAbsolute)},
	{`\\?\C:\x`, ClassUNC, wantKind(KindAbsolute)},
	{`\\.\PhysicalDrive0`, ClassUNC, wantKind(KindAbsolute)},
	{`\\?\UNC\server\share`, ClassUNC, wantKind(KindAbsolute)},
	{"//?/x", ClassUNC, wantKind(KindAbsolute)},

	// ---- 8.3 short names ---------------------------------------------------
	{"PROGRA~1", ClassShortName, wantKind(KindShortName)},
	{"VERYLO~1.TXT", ClassShortName, wantKind(KindShortName)},
	{"dir/PROGRA~1/x", ClassShortName, wantKind(KindShortName)},
	{"ABCDEF~12", ClassShortName, wantKind(KindShortName)},
	{"verylo~1.txt", ClassShortName, wantKind(KindShortName)},

	// ---- alternate data streams --------------------------------------------
	{"file.txt:stream", ClassADS, wantKind(KindColon)},
	{"file.txt::$DATA", ClassADS, wantKind(KindColon)},
	{"dir/file.txt:stream", ClassADS, wantKind(KindColon)},
	{"file.txt:", ClassADS, wantKind(KindColon)},
	{":stream", ClassADS, wantKind(KindColon)},
	{"::$INDEX_ALLOCATION", ClassADS, wantKind(KindColon)},

	// ---- trailing dots and spaces ------------------------------------------
	{"foo.", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo. ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo .", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"dir/foo./bar", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"dir/foo /bar", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{".env.", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{".git ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},

	// ---- reserved device names ---------------------------------------------
	{"NUL", ClassReserved, wantKind(KindReservedName)},
	{"nul", ClassReserved, wantKind(KindReservedName)},
	{"NuL", ClassReserved, wantKind(KindReservedName)},
	{"NUL.txt", ClassReserved, wantKind(KindReservedName)},
	{"nul.tar.gz", ClassReserved, wantKind(KindReservedName)},
	{"CON", ClassReserved, wantKind(KindReservedName)},
	{"CON.txt", ClassReserved, wantKind(KindReservedName)},
	{"PRN", ClassReserved, wantKind(KindReservedName)},
	{"AUX", ClassReserved, wantKind(KindReservedName)},
	{"COM1", ClassReserved, wantKind(KindReservedName)},
	{"COM9.log", ClassReserved, wantKind(KindReservedName)},
	{"LPT1", ClassReserved, wantKind(KindReservedName)},
	{"lpt9.log", ClassReserved, wantKind(KindReservedName)},
	{"dir/NUL.txt", ClassReserved, wantKind(KindReservedName)},
	{"CON:stream", ClassReserved, wantKind(KindReservedName)},

	// ---- case tricks -------------------------------------------------------
	{"nUl.TxT", ClassCaseTrick, wantKind(KindReservedName)},
	{"cOn.TxT", ClassCaseTrick, wantKind(KindReservedName)},
	{"lPt1.LoG", ClassCaseTrick, wantKind(KindReservedName)},
	{".GIT/config", ClassCaseTrick, wantKind(KindBlockedName)},
	{".Env", ClassCaseTrick, wantKind(KindBlockedName)},
	{".ReAsSaY/db", ClassCaseTrick, wantKind(KindBlockedName)},

	// ---- unicode lookalikes ------------------------------------------------
	{"COM\u00B9", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"COM\u00B2", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"COM\u00B3", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"LPT\u00B9", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"lpt\u00B3.txt", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"a\uFF0Fb", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // FULLWIDTH SOLIDUS
	{"a\uFF3Cb", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // FULLWIDTH REVERSE SOLIDUS
	{"a\u2215b", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // DIVISION SLASH
	{"a\u2044b", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // FRACTION SLASH
	{"a\uFF1Ab", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // FULLWIDTH COLON
	{"a\uFE55b", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // SMALL COLON
	{"a\u2236b", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // RATIO
	{"a\u200Bb", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // ZERO WIDTH SPACE
	{"a\u202Eb", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // RTL OVERRIDE
	{"a\uFEFFb", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // BOM
	{"a\u00A0b", ClassUnicodeLookalike, wantKind(KindInvalidRune)}, // NBSP

	// ---- overlong UTF-8 and invalid UTF-8 ----------------------------------
	// Overlong encodings of '.' (0xC0 0xAE) and '/' (0xC0 0xAF), plus a bare
	// invalid byte. A lexical validator must treat these as opaque bytes and
	// refuse them; it must never decode them back into a dot or a slash.
	{"\xC0\xAE\xC0\xAE/\xC0\xAF", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xC0\xAF/etc/passwd", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"a\xC0\xAE", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xFF\xFE", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xED\xA0\x80", ClassOverlongUTF8, wantKind(KindInvalidRune)},     // surrogate
	{"\xF4\x90\x80\x80", ClassOverlongUTF8, wantKind(KindInvalidRune)}, // > U+10FFFF

	// ---- control characters ------------------------------------------------
	{"a\x00b", ClassControl, wantKind(KindInvalidRune)},
	{"\x00", ClassControl, wantKind(KindInvalidRune)},
	{"a\tb", ClassControl, wantKind(KindInvalidRune)},
	{"a\nb", ClassControl, wantKind(KindInvalidRune)},
	{"a\rb", ClassControl, wantKind(KindInvalidRune)},
	{"a\x1Bb", ClassControl, wantKind(KindInvalidRune)},
	{"a\x7Fb", ClassControl, wantKind(KindInvalidRune)},

	// ---- empty components --------------------------------------------------
	{"", ClassEmpty, wantKind(KindEmpty)},
	{"a//b", ClassEmpty, wantKind(KindEmpty)},
	{`a\\b`, ClassEmpty, wantKind(KindEmpty)},
	{"a/b/", ClassEmpty, wantKind(KindEmpty)},
	{`a\b\`, ClassEmpty, wantKind(KindEmpty)},
	{"a///b", ClassEmpty, wantKind(KindEmpty)},
}

// LengthClassCases builds the length-class rows. They are generated rather than
// written out because a literal 4096-character string in the source would be
// unreviewable, and because the exact boundary (260) must be exercised on both
// sides.
func LengthClassCases() []AttackCase {
	deep := make([]byte, 0, 512)
	for i := 0; i < 200; i++ {
		deep = append(deep, 'a', '/')
	}
	deep = append(deep, 'z')

	long := make([]byte, 4096)
	for i := range long {
		long[i] = 'x'
	}

	return []AttackCase{
		{string(deep), ClassLength, wantKind(KindTooLong)},
		{string(long), ClassLength, wantKind(KindTooLong)},
		{repeatComponent(MaxComponentLen), ClassLength, nil},
		{repeatComponent(MaxComponentLen + 1), ClassLength, wantKind(KindTooLong)},
	}
}

// repeatComponent returns a single legal component of exactly n bytes.
func repeatComponent(n int) string {
	if n < 1 {
		return ""
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
