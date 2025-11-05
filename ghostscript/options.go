package ghostscript

/*
   alc1900 alc2000 alc4000 alc4100 alc8500 alc8600 alc9100 ap3250 appledmp
   appleraster atx23 atx24 atx38 bbox bit bitcmyk bitrgb bitrgbtags bj10e
   bj10v bj10vh bj200 bjc600 bjc800 bjc880j bjccmyk bjccolor bjcgray bjcmono
   bmp16 bmp16m bmp256 bmp32b bmpgray bmpmono bmpsep1 bmpsep8 ccr cdeskjet
   cdj1600 cdj500 cdj550 cdj670 cdj850 cdj880 cdj890 cdj970 cdjcolor cdjmono
   cdnj500 cfax chp2200 cif cljet5 cljet5c cljet5pr coslw2p coslwxl cups
   declj250 deskjet devicen dfaxhigh dfaxlow display dj505j djet500 djet500c
   dl2100 dnj650c docxwrite epl2050 epl2050p epl2120 epl2500 epl2750 epl5800
   epl5900 epl6100 epl6200 eplcolor eplmono eps2write eps9high eps9mid epson
   epsonc escp escpage faxg3 faxg32d faxg4 fmlbp fmpr fpng fs600 gdi hl1240
   hl1250 hl7x0 hocr hpdj1120c hpdj310 hpdj320 hpdj340 hpdj400 hpdj500
   hpdj500c hpdj510 hpdj520 hpdj540 hpdj550c hpdj560c hpdj600 hpdj660c
   hpdj670c hpdj680c hpdj690c hpdj850c hpdj855c hpdj870c hpdj890c hpdjplus
   hpdjportable ibmpro ijs imagen inferno ink_cov inkcov itk24i itk38 iwhi
   iwlo iwlq jetp3852 jj100 jpeg jpegcmyk jpeggray la50 la70 la75 la75plus
   laserjet lbp310 lbp320 lbp8 lex2050 lex3200 lex5700 lex7000 lips2p lips3
   lips4 lips4v lj250 lj3100sw lj4dith lj4dithp lj5gray lj5mono ljet2p ljet3
   ljet3d ljet4 ljet4d ljet4pjl ljetplus ln03 lp1800 lp1900 lp2000 lp2200
   lp2400 lp2500 lp2563 lp3000c lp7500 lp7700 lp7900 lp8000 lp8000c lp8100
   lp8200c lp8300c lp8300f lp8400f lp8500c lp8600 lp8600f lp8700 lp8800c
   lp8900 lp9000b lp9000c lp9100 lp9200b lp9200c lp9300 lp9400 lp9500c
   lp9600 lp9600s lp9800c lps4500 lps6500 lq850 lxm3200 lxm5700m m8510
   md1xMono md2k md50Eco md50Mono md5k mgr4 mgr8 mgrgray2 mgrgray4 mgrgray8
   mgrmono miff24 mj500c mj6000c mj700v2c mj8000c ml600 necp6 npdl nullpage
   oce9050 ocr oki182 oki4w okiibm oprp opvp paintjet pam pamcmyk32 pamcmyk4
   pbm pbmraw pcl3 pclm pclm8 pcx16 pcx24b pcx256 pcxcmyk pcxgray pcxmono
   pdfimage24 pdfimage32 pdfimage8 pdfocr24 pdfocr32 pdfocr8 pdfwrite
   pdfwrite pdfwrite pgm pgmraw pgnm pgnmraw photoex picty180 pj pjetxl pjxl
   pjxl300 pkm pkmraw pksm pksmraw plan plan9bm planc plang plank planm plib
   plibc plibg plibk plibm png16 png16m png16malpha png256 png48 pngalpha
   pnggray pngmono pngmonod pnm pnmraw ppm ppmraw pppm pr1000 pr1000_4 pr150
   pr201 ps2write psdcmyk psdcmyk16 psdcmykog psdcmyktags psdcmyktags16
   psdrgb psdrgb16 psdrgbtags pwgraster pxlcolor pxlmono r4081 rinkj rpdl
   samsunggdi sj48 spotcmyk st800 stcolor t4693d2 t4693d4 t4693d8 tek4696
   tiff12nc tiff24nc tiff32nc tiff48nc tiff64nc tiffcrle tiffg3 tiffg32d
   tiffg4 tiffgray tifflzw tiffpack tiffscaled tiffscaled24 tiffscaled32
   tiffscaled4 tiffscaled8 tiffsep tiffsep1 txtwrite uniprint urf urfcmyk
   urfgray urfrgb x11 x11alpha x11cmyk x11cmyk2 x11cmyk4 x11cmyk8 x11gray2
   x11gray4 x11mono x11rg16x x11rg32x xcf xes xpswrite
*/

type Device string
type PaperSize string

const (
	DevicePDFWrite Device = "pdfwrite"
	DevicePNG16m   Device = "png16m"
	DeviceJPEG     Device = "jpeg"
	DeviceTiff24nc Device = "tiff24nc"
	DeviceCups     Device = "cups"
)

const (
	PaperSizeA4     PaperSize = "a4"
	PaperSizeLetter PaperSize = "letter"
)

type config struct {
	gsPath                string
	device                Device
	outputFile            string
	compatibilityLevel    string
	pdfSettings           string
	inputFile             string
	paperSize             PaperSize
	nopause               bool
	batch                 bool
	quiet                 bool
	detectDuplicateImages bool
	compressFonts         bool
	subsetFonts           bool
	embedFonts            bool
	noDisplay             bool
	noPlateFonts          bool
	safer                 bool
}

func DefaultOptions() []Option {
	return []Option{
		WithGSPath("/usr/bin/gs"),
		WithDevice(DevicePDFWrite),
		WithPaperSize(PaperSizeLetter),
		WithNoPause(),
		WithBatch(),
		WithQuiet(),
		WithDetectDuplicateImages(),
		WithCompressFonts(),
		WithSubsetFonts(),
		WithEmbedFonts(),
		WithNoDisplay(),
		WithNoPlateFonts(),
		WithSafer(),
	}
}

type Option func(*config)

func WithGSPath(path string) Option {
	return func(c *config) {
		c.gsPath = path
	}
}

// WithDevice sets the output device for Ghostscript.
func WithDevice(device Device) Option {
	return func(c *config) {
		c.device = device
	}
}

func WithInputFile(inputFile string) Option {
	return func(c *config) {
		c.inputFile = inputFile
	}
}

// WithOutputFile sets the output file path for Ghostscript.
func WithOutputFile(outputFile string) Option {
	return func(c *config) {
		c.outputFile = outputFile
	}
}

// WithPaperSize sets the paper size for Ghostscript.
func WithPaperSize(paperSize PaperSize) Option {
	return func(c *config) {
		c.paperSize = paperSize
	}
}

// WithPDFSettings sets the PDF settings for Ghostscript.
func WithPDFSettings(settings string) Option {
	return func(c *config) {
		c.pdfSettings = settings
	}
}

// WithCompatibilityLevel sets the compatibility level for Ghostscript.
func WithCompatibilityLevel(level string) Option {
	return func(c *config) {
		c.compatibilityLevel = level
	}
}

// WithNoPause disables pausing after each page.
func WithNoPause() Option {
	return func(c *config) {
		c.nopause = true
	}
}

// WithBatch enables batch processing.
func WithBatch() Option {
	return func(c *config) {
		c.batch = true
	}
}

// WithQuiet enables quiet mode.
func WithQuiet() Option {
	return func(c *config) {
		c.quiet = true
	}
}

// WithDetectDuplicateImages enables duplicate image detection.
func WithDetectDuplicateImages() Option {
	return func(c *config) {
		c.detectDuplicateImages = true
	}
}

// WithCompressFonts enables font compression.
func WithCompressFonts() Option {
	return func(c *config) {
		c.compressFonts = true
	}
}

// WithSubsetFonts enables font subsetting.
func WithSubsetFonts() Option {
	return func(c *config) {
		c.subsetFonts = true
	}
}

// WithEmbedFonts enables font embedding.
func WithEmbedFonts() Option {
	return func(c *config) {
		c.embedFonts = true
	}
}

// WithNoDisplay disables display output.
func WithNoDisplay() Option {
	return func(c *config) {
		c.noDisplay = true
	}
}

// WithNoPlateFonts disables the use of Type 3 fonts.
func WithNoPlateFonts() Option {
	return func(c *config) {
		c.noPlateFonts = true
	}
}

// WithSafer enables safer mode.
func WithSafer() Option {
	return func(c *config) {
		c.safer = true
	}
}
