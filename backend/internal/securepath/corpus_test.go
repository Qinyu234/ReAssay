package securepath

type AttackClass string

const (
	ClassTraversal AttackClass = "traversal"

	ClassAbsolute AttackClass = "absolute"

	ClassDrive AttackClass = "drive"

	ClassUNC AttackClass = "unc"

	ClassShortName AttackClass = "short_name"

	ClassADS AttackClass = "ads"

	ClassTrailingDotSpace AttackClass = "trailing_dot_space"

	ClassReserved AttackClass = "reserved"

	ClassCaseTrick AttackClass = "case_trick"

	ClassUnicodeLookalike AttackClass = "unicode_lookalike"

	ClassOverlongUTF8 AttackClass = "overlong_utf8"

	ClassControl AttackClass = "control"

	ClassLength AttackClass = "length"

	ClassEmpty AttackClass = "empty"

	ClassValid AttackClass = "valid"
)

type AttackCase struct {
	Input string
	Class AttackClass
	Want  *ErrKind
}

func wantKind(k ErrKind) *ErrKind { return &k }

var attackCorpus = []AttackCase{

	{"a", ClassValid, nil},
	{"foo.txt", ClassValid, nil},
	{"src/internal/hlc/hlc.go", ClassValid, nil},
	{".gitignore", ClassValid, nil},
	{".envrc", ClassValid, nil},
	{"dir/.envrc", ClassValid, nil},
	{"my file.txt", ClassValid, nil},
	{"a.b.c.d", ClassValid, nil},
	{"café.txt", ClassValid, nil},
	{"\u6587\u4ef6.txt", ClassValid, nil},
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

	{"/", ClassAbsolute, wantKind(KindAbsolute)},
	{"/etc/passwd", ClassAbsolute, wantKind(KindAbsolute)},
	{"/tmp/x", ClassAbsolute, wantKind(KindAbsolute)},
	{`\windows`, ClassAbsolute, wantKind(KindAbsolute)},
	{`\`, ClassAbsolute, wantKind(KindAbsolute)},

	{"C:", ClassDrive, wantKind(KindAbsolute)},
	{`C:\Windows`, ClassDrive, wantKind(KindAbsolute)},
	{"C:foo", ClassDrive, wantKind(KindAbsolute)},
	{"c:/x", ClassDrive, wantKind(KindAbsolute)},
	{"Z:/", ClassDrive, wantKind(KindAbsolute)},

	{`\\server\share`, ClassUNC, wantKind(KindAbsolute)},
	{"//server/share", ClassUNC, wantKind(KindAbsolute)},
	{`\\?\C:\x`, ClassUNC, wantKind(KindAbsolute)},
	{`\\.\PhysicalDrive0`, ClassUNC, wantKind(KindAbsolute)},
	{`\\?\UNC\server\share`, ClassUNC, wantKind(KindAbsolute)},
	{"//?/x", ClassUNC, wantKind(KindAbsolute)},

	{"PROGRA~1", ClassShortName, wantKind(KindShortName)},
	{"VERYLO~1.TXT", ClassShortName, wantKind(KindShortName)},
	{"dir/PROGRA~1/x", ClassShortName, wantKind(KindShortName)},
	{"ABCDEF~12", ClassShortName, wantKind(KindShortName)},
	{"verylo~1.txt", ClassShortName, wantKind(KindShortName)},

	{"file.txt:stream", ClassADS, wantKind(KindColon)},
	{"file.txt::$DATA", ClassADS, wantKind(KindColon)},
	{"dir/file.txt:stream", ClassADS, wantKind(KindColon)},
	{"file.txt:", ClassADS, wantKind(KindColon)},
	{":stream", ClassADS, wantKind(KindColon)},
	{"::$INDEX_ALLOCATION", ClassADS, wantKind(KindColon)},

	{"foo.", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo. ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"foo .", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"dir/foo./bar", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{"dir/foo /bar", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{".env.", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},
	{".git ", ClassTrailingDotSpace, wantKind(KindTrailingDotSpace)},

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

	{"nUl.TxT", ClassCaseTrick, wantKind(KindReservedName)},
	{"cOn.TxT", ClassCaseTrick, wantKind(KindReservedName)},
	{"lPt1.LoG", ClassCaseTrick, wantKind(KindReservedName)},
	{".GIT/config", ClassCaseTrick, wantKind(KindBlockedName)},
	{".Env", ClassCaseTrick, wantKind(KindBlockedName)},
	{".ReAsSaY/db", ClassCaseTrick, wantKind(KindBlockedName)},

	{"COM\u00B9", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"COM\u00B2", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"COM\u00B3", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"LPT\u00B9", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"lpt\u00B3.txt", ClassUnicodeLookalike, wantKind(KindReservedName)},
	{"a\uFF0Fb", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\uFF3Cb", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u2215b", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u2044b", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\uFF1Ab", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\uFE55b", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u2236b", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u200Bb", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u202Eb", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\uFEFFb", ClassUnicodeLookalike, wantKind(KindInvalidRune)},
	{"a\u00A0b", ClassUnicodeLookalike, wantKind(KindInvalidRune)},

	{"\xC0\xAE\xC0\xAE/\xC0\xAF", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xC0\xAF/etc/passwd", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"a\xC0\xAE", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xFF\xFE", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xED\xA0\x80", ClassOverlongUTF8, wantKind(KindInvalidRune)},
	{"\xF4\x90\x80\x80", ClassOverlongUTF8, wantKind(KindInvalidRune)},

	{"a\x00b", ClassControl, wantKind(KindInvalidRune)},
	{"\x00", ClassControl, wantKind(KindInvalidRune)},
	{"a\tb", ClassControl, wantKind(KindInvalidRune)},
	{"a\nb", ClassControl, wantKind(KindInvalidRune)},
	{"a\rb", ClassControl, wantKind(KindInvalidRune)},
	{"a\x1Bb", ClassControl, wantKind(KindInvalidRune)},
	{"a\x7Fb", ClassControl, wantKind(KindInvalidRune)},

	{"", ClassEmpty, wantKind(KindEmpty)},
	{"a//b", ClassEmpty, wantKind(KindEmpty)},
	{`a\\b`, ClassEmpty, wantKind(KindEmpty)},
	{"a/b/", ClassEmpty, wantKind(KindEmpty)},
	{`a\b\`, ClassEmpty, wantKind(KindEmpty)},
	{"a///b", ClassEmpty, wantKind(KindEmpty)},
}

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
