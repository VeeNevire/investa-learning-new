// Package model memetakan tabel MySQL lama ke struct GORM, satu struct per tabel.
//
// Dipakai untuk INSERT, UPDATE, dan membaca kolom di logika bisnis. Untuk respons JSON
// pakai row.Row, bukan struct ini: bentuk tanggal dan angkanya mengikuti API lama.
package model

import "time"

type Admin struct {
	UserID string  `gorm:"column:userID;primaryKey"`
	PassID *string `gorm:"column:passID" json:"-"`
	Nama   *string `gorm:"column:nama"`
}

func (Admin) TableName() string { return "admin" }

type Agreement struct {
	Agreement string `gorm:"column:agreement"`
	ID        int    `gorm:"column:id;primaryKey;autoIncrement"`
}

func (Agreement) TableName() string { return "agreement" }

type Background struct {
	ID             int    `gorm:"column:id;primaryKey;autoIncrement"`
	NamaBackground string `gorm:"column:nama_background"`
	Background     string `gorm:"column:background"`
	Status         int    `gorm:"column:status"`
}

func (Background) TableName() string { return "background" }

type Berita struct {
	IDBerita      int       `gorm:"column:id_berita"`
	CategoryID    int       `gorm:"column:category_id"`
	IDSub         *int      `gorm:"column:id_sub"`
	IDSektor      *int      `gorm:"column:id_sektor"`
	Judul         string    `gorm:"column:judul"`
	Ringkasan     string    `gorm:"column:ringkasan"`
	Lengkap       string    `gorm:"column:lengkap"`
	Tanggal       time.Time `gorm:"column:tanggal"`
	TanggalManual time.Time `gorm:"column:tanggal_manual"`
	Foto          *string   `gorm:"column:foto"`
	Status        *string   `gorm:"column:status"`       // enum('Processed','Declined','Approved')
	StatusAktif   *string   `gorm:"column:status_aktif"` // enum('Aktif','Tidak Aktif')
	TotalAkses    *int      `gorm:"column:total_akses"`
	Free          *string   `gorm:"column:free"` // enum('true','false')
	CreatedBy     *int      `gorm:"column:created_by"`
	ImageNo       *string   `gorm:"column:image_no"`
	IDInvestor    *int      `gorm:"column:id_investor"`
}

func (Berita) TableName() string { return "berita" }

type BeritaAkses struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	IDBerita  int       `gorm:"column:id_berita"`
	IPAddress string    `gorm:"column:ip_address"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (BeritaAkses) TableName() string { return "berita_akses" }

type BeritaAlias struct {
	ID        int    `gorm:"column:id;primaryKey;autoIncrement"`
	IDBerita  int    `gorm:"column:id_berita"`
	NamaAlias string `gorm:"column:nama_alias"`
}

func (BeritaAlias) TableName() string { return "berita_alias" }

type BeritaKomentar struct {
	ID       int    `gorm:"column:id;primaryKey;autoIncrement"`
	IDBerita int    `gorm:"column:id_berita"`
	Status   string `gorm:"column:status"` // enum('true','false')
}

func (BeritaKomentar) TableName() string { return "berita_komentar" }

type BeritaOrder struct {
	IDOrder         int        `gorm:"column:id_order;primaryKey;autoIncrement"`
	Invoice         string     `gorm:"column:invoice"`
	IDPeserta       *string    `gorm:"column:id_peserta"`
	IDLangganan     *int       `gorm:"column:id_langganan"`
	IDBeritaPaket   *int       `gorm:"column:id_berita_paket"`
	IDPrice         *int       `gorm:"column:id_price"`
	BuktiPembayaran *string    `gorm:"column:bukti_pembayaran"`
	TabOrder        *string    `gorm:"column:tab_order"`    // enum('selesai','checkout','pembayaran')
	StatusOrder     *string    `gorm:"column:status_order"` // enum('expired','requested','approved')
	TanggalOrder    *time.Time `gorm:"column:tanggal_order"`
	Expired         *time.Time `gorm:"column:expired"`
	Midtrans        int        `gorm:"column:midtrans"`
	TotalHarga      int        `gorm:"column:total_harga"`
	CreatedAt       *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt       *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (BeritaOrder) TableName() string { return "berita_order" }

type BeritaOrderDeal struct {
	IDDeal       int        `gorm:"column:id_deal;primaryKey;autoIncrement"`
	Invoice      *string    `gorm:"column:invoice"`
	Price        *int       `gorm:"column:price"`
	Discount     *int       `gorm:"column:discount"`
	CostPayment  *int       `gorm:"column:cost_payment"`
	TotalPayment *int       `gorm:"column:total_payment"`
	Midtrans     *string    `gorm:"column:midtrans"`
	CreatedAt    *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt    *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (BeritaOrderDeal) TableName() string { return "berita_order_deal" }

type BeritaPaket struct {
	IDBeritaPaket int        `gorm:"column:id_berita_paket;primaryKey;autoIncrement"`
	NamaPaket     *string    `gorm:"column:nama_paket"`
	Aktif         *string    `gorm:"column:aktif"`    // enum('true','false')
	Kategori      *string    `gorm:"column:kategori"` // enum('gratis','berbayar')
	CreatedAt     *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt     *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (BeritaPaket) TableName() string { return "berita_paket" }

type BeritaPrice struct {
	IDPrice       int        `gorm:"column:id_price;primaryKey;autoIncrement"`
	IDBeritaPaket *int       `gorm:"column:id_berita_paket"`
	Duration      *int       `gorm:"column:duration"`
	Type          *string    `gorm:"column:type"` // enum('hari','bulan','tahun')
	Price         *int       `gorm:"column:price"`
	CreatedAt     *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt     *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (BeritaPrice) TableName() string { return "berita_price" }

type Bukutamu struct {
	IDBtamu      int       `gorm:"column:id_btamu;primaryKey;autoIncrement"`
	Nama         *string   `gorm:"column:nama"`
	Email        *string   `gorm:"column:email"`
	NoTelp       *string   `gorm:"column:no_telp"`
	Kelamin      *string   `gorm:"column:kelamin"` // enum('P','W')
	Komentar     *string   `gorm:"column:komentar"`
	Tanggal      time.Time `gorm:"column:tanggal"`
	StatusTampil *string   `gorm:"column:status_tampil"` // enum('N','Y')
}

func (Bukutamu) TableName() string { return "bukutamu" }

type Counter struct {
	Counter int `gorm:"column:counter"`
}

func (Counter) TableName() string { return "counter" }

type FloatingVideo struct {
	ID     int    `gorm:"column:id;primaryKey;autoIncrement"`
	Judul  string `gorm:"column:judul"`
	Link   string `gorm:"column:link"`
	Status int    `gorm:"column:status"`
}

func (FloatingVideo) TableName() string { return "floating_video" }

type FloatingVideoSetting struct {
	ID       int `gorm:"column:id"`
	Autoplay int `gorm:"column:autoplay"`
	Mute     int `gorm:"column:mute"`
}

func (FloatingVideoSetting) TableName() string { return "floating_video_setting" }

type Guru struct {
	IDG         string `gorm:"column:idg;primaryKey"`
	KdPelajaran string `gorm:"column:kd_pelajaran"`
	Namag       string `gorm:"column:namag"`
	Kelamin     string `gorm:"column:kelamin"` // enum('P','W')
	Userg       string `gorm:"column:userg"`
	Passg       string `gorm:"column:passg" json:"-"`
	Access      string `gorm:"column:access"`
	Statusaktif string `gorm:"column:statusaktif"` // enum('NO','YES')
}

func (Guru) TableName() string { return "guru" }

type GuruKoordinasi struct {
	IDG *string `gorm:"column:idg"`
	UID *string `gorm:"column:uid"`
}

func (GuruKoordinasi) TableName() string { return "guru_koordinasi" }

type Info struct {
	ID    int    `gorm:"column:id;primaryKey;autoIncrement"`
	IDG   string `gorm:"column:idg"`
	Judul string `gorm:"column:judul"`
	Info  string `gorm:"column:info"`
}

func (Info) TableName() string { return "info" }

type Komentar struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	IDParent  *int      `gorm:"column:id_parent"`
	IDBerita  int       `gorm:"column:id_berita"`
	IDUser    string    `gorm:"column:id_user"`
	BelongsTo string    `gorm:"column:belongs_to"`
	Komentar  string    `gorm:"column:komentar"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (Komentar) TableName() string { return "komentar" }

type KomentarLike struct {
	ID         int    `gorm:"column:id;primaryKey;autoIncrement"`
	IDUser     string `gorm:"column:id_user"`
	BelongsTo  string `gorm:"column:belongs_to"`
	IDKomentar int    `gorm:"column:id_komentar"`
	IsLike     int    `gorm:"column:isLike"`
}

func (KomentarLike) TableName() string { return "komentar_like" }

type LanggananBerita struct {
	IDLangganan  int        `gorm:"column:id_langganan;primaryKey;autoIncrement"`
	Nama         *string    `gorm:"column:nama"`
	Pekerjaan    *string    `gorm:"column:pekerjaan"`
	Institusi    *string    `gorm:"column:institusi"`
	Email        *string    `gorm:"column:email"`
	NoTelp       *string    `gorm:"column:no_telp"`
	Verification *string    `gorm:"column:verification"`
	Username     *string    `gorm:"column:username"`
	Password     *string    `gorm:"column:password" json:"-"`
	Statusaktif  string     `gorm:"column:statusaktif"` // enum('true','false')
	CreatedAt    *time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (LanggananBerita) TableName() string { return "langganan_berita" }

type Latihan struct {
	Nolatihan      string    `gorm:"column:nolatihan;primaryKey"`
	UID            *string   `gorm:"column:uid"`
	Tanggal        time.Time `gorm:"column:tanggal"`
	Status         string    `gorm:"column:status"` // enum('AKTIF','SELESAI')
	KdPelajaran    string    `gorm:"column:kd_pelajaran"`
	Kelas          string    `gorm:"column:kelas"`           // enum('I','II','III')
	KeputusanLulus string    `gorm:"column:keputusan_lulus"` // enum('LULUS','GAGAL','BELUM')
}

func (Latihan) TableName() string { return "latihan" }

type LatihanDetail struct {
	ID        int     `gorm:"column:id;primaryKey;autoIncrement"`
	Nolatihan *string `gorm:"column:nolatihan"`
	Kelas     int     `gorm:"column:kelas"`
	KdSoal    *string `gorm:"column:kd_soal"`
	Jawab     *string `gorm:"column:jawab"` // enum('A','B','C','D','E')
	No        int     `gorm:"column:no"`
}

func (LatihanDetail) TableName() string { return "latihan_detail" }

type Latihanhasil struct {
	No          int       `gorm:"column:no;primaryKey;autoIncrement"`
	Nolatihan   *string   `gorm:"column:nolatihan"`
	KdPelajaran *string   `gorm:"column:kd_pelajaran"`
	Jumbenar    int       `gorm:"column:jumbenar"`
	Nilai       int       `gorm:"column:nilai"`
	TglAmbil    time.Time `gorm:"column:tgl_ambil"`
}

func (Latihanhasil) TableName() string { return "latihanhasil" }

type Logo struct {
	ID       int    `gorm:"column:id;primaryKey;autoIncrement"`
	NamaLogo string `gorm:"column:nama_logo"`
	Logo     string `gorm:"column:logo"`
	Status   int    `gorm:"column:status"`
}

func (Logo) TableName() string { return "logo" }

type Logo2 struct {
	ID       int    `gorm:"column:id;primaryKey;autoIncrement"`
	NamaLogo string `gorm:"column:nama_logo"`
	Logo     string `gorm:"column:logo"`
	Status   int    `gorm:"column:status"`
}

func (Logo2) TableName() string { return "logo2" }

type MJenisUjian struct {
	JenisUjianID    int     `gorm:"column:jenis_ujian_id;primaryKey;autoIncrement:false"`
	JenisUjianDesc  *string `gorm:"column:jenis_ujian_desc"`
	JenisUjianDesc2 *string `gorm:"column:jenis_ujian_desc2"`
	NilaiLulus      int     `gorm:"column:nilai_lulus"`
}

func (MJenisUjian) TableName() string { return "m_jenis_ujian" }

type MKelas struct {
	KelasID   *string `gorm:"column:kelas_id"`
	KelasDesc *string `gorm:"column:kelas_desc"`
	ID        int     `gorm:"column:id;primaryKey;autoIncrement"`
}

func (MKelas) TableName() string { return "m_kelas" }

type MateriSubmit struct {
	IDMateriSubmit int        `gorm:"column:id_materi_submit;primaryKey;autoIncrement"`
	NoMateri       *int       `gorm:"column:no_materi"`
	UID            *string    `gorm:"column:uid"`
	Masuk          *time.Time `gorm:"column:masuk"`
	Keluar         *time.Time `gorm:"column:keluar"`
}

func (MateriSubmit) TableName() string { return "materi_submit" }

type NewsTickerSetting struct {
	ID      int       `gorm:"column:id;primaryKey;autoIncrement"`
	Tanggal time.Time `gorm:"column:tanggal"`
}

func (NewsTickerSetting) TableName() string { return "news_ticker_setting" }

type Paket struct {
	PaketID   int    `gorm:"column:paket_id;primaryKey;autoIncrement"`
	PaketDesc string `gorm:"column:paket_desc"`
}

func (Paket) TableName() string { return "paket" }

type Pelajaran struct {
	KdPelajaran     string  `gorm:"column:kd_pelajaran;primaryKey"`
	NmPelajaran     *string `gorm:"column:nm_pelajaran"`
	KdStatis        *string `gorm:"column:kd_statis"`
	Soalbagi        int     `gorm:"column:soalbagi"`
	Waktu           int     `gorm:"column:waktu"`
	Skorlulus       int     `gorm:"column:skorlulus"`
	StatusPelajaran int     `gorm:"column:status_pelajaran"`
}

func (Pelajaran) TableName() string { return "pelajaran" }

type PelajaranMateri struct {
	KdMateri    string  `gorm:"column:kd_materi;primaryKey"`
	KdPelajaran *string `gorm:"column:kd_pelajaran"`
	BagianKe    int     `gorm:"column:bagian_ke"`
	Judul       *string `gorm:"column:judul"`
	Definisi    *string `gorm:"column:definisi"`
	File        *string `gorm:"column:file"`
}

func (PelajaranMateri) TableName() string { return "pelajaran_materi" }

type Peserta struct {
	UID            string    `gorm:"column:uid;primaryKey"`
	Userid         string    `gorm:"column:userid"`
	Password       *string   `gorm:"column:password" json:"-"`
	Noinduk        *string   `gorm:"column:noinduk"`
	Nama           *string   `gorm:"column:nama"`
	Institusi      *string   `gorm:"column:institusi"`
	Profesi        *string   `gorm:"column:profesi"`
	Kelamin        *string   `gorm:"column:kelamin"` // enum('P','W')
	TglLahir       time.Time `gorm:"column:tgl_lahir"`
	Alamat         *string   `gorm:"column:alamat"`
	Telepon        *string   `gorm:"column:telepon"`
	Email          *string   `gorm:"column:email"`
	TglDaftar      time.Time `gorm:"column:tgl_daftar"`
	Foto           *string   `gorm:"column:foto"`
	Statusaktif    string    `gorm:"column:statusaktif"` // enum('NO','YES')
	Kelas          string    `gorm:"column:kelas"`       // enum('I','II','III')
	KelasTemp      string    `gorm:"column:kelas_temp"`
	JenisUjian     int       `gorm:"column:jenis_ujian"`
	JenisUjianTemp int       `gorm:"column:jenis_ujian_temp"`
	Verification   string    `gorm:"column:verification"`
	Waktu          int       `gorm:"column:waktu"`
}

func (Peserta) TableName() string { return "peserta" }

type PesertaCard struct {
	ID         int    `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta string `gorm:"column:uid_peserta"`
	QrPosition int    `gorm:"column:qr_position"`
	Background string `gorm:"column:background"`
}

func (PesertaCard) TableName() string { return "peserta_card" }

type PesertaCardBackground struct {
	ID         int     `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta *string `gorm:"column:uid_peserta"`
	Instansi   string  `gorm:"column:instansi"`
	Image      string  `gorm:"column:image"`
}

func (PesertaCardBackground) TableName() string { return "peserta_card_background" }

type PesertaCV struct {
	ID         int    `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta string `gorm:"column:uid_peserta"`
	Image      string `gorm:"column:image"`
}

func (PesertaCV) TableName() string { return "peserta_cv" }

type PesertaProfessionalCard struct {
	ID         int     `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta string  `gorm:"column:uid_peserta"`
	QrPosition string  `gorm:"column:qr_position"` // enum('1','2','3','4')
	Background int     `gorm:"column:background"`
	Password   *string `gorm:"column:password" json:"-"`
}

func (PesertaProfessionalCard) TableName() string { return "peserta_professional_card" }

type PesertaSertifikat struct {
	ID         int    `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta string `gorm:"column:uid_peserta"`
	Acara      string `gorm:"column:acara"`
	Judul      string `gorm:"column:judul"`
	Sertifikat string `gorm:"column:sertifikat"`
}

func (PesertaSertifikat) TableName() string { return "peserta_sertifikat" }

type RingkasanDagang struct {
	IDDagang   int        `gorm:"column:id_dagang;primaryKey;autoIncrement"`
	Nama       *string    `gorm:"column:nama"`
	T1         *string    `gorm:"column:t_1"`
	T          *string    `gorm:"column:t"`
	Selisih    *string    `gorm:"column:selisih"`
	Persentase *string    `gorm:"column:persentase"`
	Kategori   *string    `gorm:"column:kategori"` // enum('saham','komoditas','currency')
	Mulai      *time.Time `gorm:"column:mulai"`
	Selesai    *time.Time `gorm:"column:selesai"`
	CreatedAt  *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt  *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (RingkasanDagang) TableName() string { return "ringkasan_dagang" }

type RunningText struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	Text      string    `gorm:"column:text"`
	Status    string    `gorm:"column:status"` // enum('true','false')
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (RunningText) TableName() string { return "running_text" }

type Sertifikat struct {
	ID         int        `gorm:"column:id;primaryKey;autoIncrement"`
	UIDPeserta string     `gorm:"column:uid_peserta"`
	Template   *int       `gorm:"column:template"`
	Judul      string     `gorm:"column:judul"`
	Noujian    *string    `gorm:"column:noujian"`
	Pengajar   string     `gorm:"column:pengajar"`
	IDTtd1     int        `gorm:"column:id_ttd_1"`
	IDTtd2     int        `gorm:"column:id_ttd_2"`
	Logo1      int        `gorm:"column:logo1"`
	Logo2      int        `gorm:"column:logo2"`
	Background int        `gorm:"column:background"`
	Sertif2    int        `gorm:"column:sertif2"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt  *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
	DeletedAt  *time.Time `gorm:"column:deleted_at"`
	Status     int        `gorm:"column:status"`
	QrCode     *string    `gorm:"column:qr_code"`
}

func (Sertifikat) TableName() string { return "sertifikat" }

type Sertifikat2 struct {
	ID         int        `gorm:"column:id;primaryKey;autoIncrement"`
	NamaSertif string     `gorm:"column:nama_sertif"`
	Sertif     string     `gorm:"column:sertif"`
	Status     int        `gorm:"column:status"`
	DeletedAt  *time.Time `gorm:"column:deleted_at"`
}

func (Sertifikat2) TableName() string { return "sertifikat2" }

type Siswa struct {
	ID         int    `gorm:"column:id;primaryKey;autoIncrement"`
	Noinduk    string `gorm:"column:noinduk"`
	Nama       string `gorm:"column:nama"`
	Kelas      string `gorm:"column:kelas"` // enum('I','II','III')
	JenisUjian int    `gorm:"column:jenis_ujian"`
}

func (Siswa) TableName() string { return "siswa" }

type Soal struct {
	KdSoal       string  `gorm:"column:kd_soal;primaryKey"`
	KdSoalStatis string  `gorm:"column:kd_soal_statis"`
	KdPelajaran  *string `gorm:"column:kd_pelajaran"`
	Kelas        string  `gorm:"column:kelas"` // enum('I','II','III')
	JenisUjian   int     `gorm:"column:jenis_ujian"`
	Soal         *string `gorm:"column:soal"`
	Soalgambar   *string `gorm:"column:soalgambar"`
	PilA         *string `gorm:"column:pil_a"`
	PilB         *string `gorm:"column:pil_b"`
	PilC         *string `gorm:"column:pil_c"`
	PilD         *string `gorm:"column:pil_d"`
	PilE         *string `gorm:"column:pil_e"`
	Kunci        *string `gorm:"column:kunci"` // enum('A','B','C','D','E')
	Solusi       *string `gorm:"column:solusi"`
	Keterangan   *string `gorm:"column:keterangan"`
	Jenis        *string `gorm:"column:jenis"`
	StatusSoal   *int    `gorm:"column:status_soal"`
}

func (Soal) TableName() string { return "soal" }

type SoalLatihan struct {
	KdSoalLatihan   string    `gorm:"column:kd_soal_latihan;primaryKey"`
	KdSoal          string    `gorm:"column:kd_soal"`
	KdPelajaran     *string   `gorm:"column:kd_pelajaran"`
	KdStatis        *int      `gorm:"column:kd_statis"`
	Kelas           string    `gorm:"column:kelas"`
	JenisUjian      int       `gorm:"column:jenis_ujian"`
	Soal            *string   `gorm:"column:soal"`
	Waktu           int       `gorm:"column:waktu"`
	NoUrut          int       `gorm:"column:no_urut"`
	UpdateBy        string    `gorm:"column:update_by"`
	DatetimeUpdated time.Time `gorm:"column:datetime_updated"`
}

func (SoalLatihan) TableName() string { return "soal_latihan" }

type SoalUjian struct {
	KdSoalUjian     string    `gorm:"column:kd_soal_ujian;primaryKey"`
	KdSoal          string    `gorm:"column:kd_soal"`
	KdPelajaran     *string   `gorm:"column:kd_pelajaran"`
	KdStatis        *int      `gorm:"column:kd_statis"`
	Kelas           string    `gorm:"column:kelas"`
	JenisUjian      int       `gorm:"column:jenis_ujian"`
	Soal            *string   `gorm:"column:soal"`
	Waktu           int       `gorm:"column:waktu"`
	NoUrut          int       `gorm:"column:no_urut"`
	UpdateBy        string    `gorm:"column:update_by"`
	DatetimeUpdated time.Time `gorm:"column:datetime_updated"`
}

func (SoalUjian) TableName() string { return "soal_ujian" }

type Subscriber struct {
	IDSubscriber int        `gorm:"column:id_subscriber;primaryKey;autoIncrement"`
	Email        *string    `gorm:"column:email"`
	Status       string     `gorm:"column:status"` // enum('true','false')
	CreatedAt    *time.Time `gorm:"column:created_at;autoCreateTime:false"`
	UpdatedAt    *time.Time `gorm:"column:updated_at;autoUpdateTime:false"`
}

func (Subscriber) TableName() string { return "subscriber" }

type TCategory struct {
	CategoryID   int     `gorm:"column:category_id;primaryKey;autoIncrement:false"`
	CategoryDesc *string `gorm:"column:category_desc"`
}

func (TCategory) TableName() string { return "t_category" }

type TImageSlide struct {
	NoImage     int     `gorm:"column:no_image;primaryKey;autoIncrement"`
	FileName    *string `gorm:"column:file_name"`
	LinkURL     *string `gorm:"column:link_url"`
	StatusImage *int    `gorm:"column:status_image"`
}

func (TImageSlide) TableName() string { return "t_image_slide" }

type TImages struct {
	ImageNo     *int    `gorm:"column:image_no"`
	ImageDesc   *string `gorm:"column:image_desc"`
	ImageStatus *int    `gorm:"column:image_status"`
	NamaGambar  *string `gorm:"column:nama_gambar"`
	FileSize    *string `gorm:"column:file_size"`
	CreatedBy   *int    `gorm:"column:created_by"`
}

func (TImages) TableName() string { return "t_images" }

type TSektor struct {
	IDSektor int     `gorm:"column:id_sektor;primaryKey;autoIncrement"`
	Sektor   *string `gorm:"column:sektor"`
}

func (TSektor) TableName() string { return "t_sektor" }

type TSubCategory struct {
	IDSub       int     `gorm:"column:id_sub;primaryKey;autoIncrement"`
	SubCategory *string `gorm:"column:sub_category"`
}

func (TSubCategory) TableName() string { return "t_sub_category" }

type TUnduhDokumentasi struct {
	NoMateri     int     `gorm:"column:no_materi;primaryKey;autoIncrement"`
	JenisUjian   *int    `gorm:"column:jenis_ujian"`
	Topik        *string `gorm:"column:topik"`
	FileName     *string `gorm:"column:file_name"`
	LinkURL      *string `gorm:"column:link_url"`
	StatusMateri *int    `gorm:"column:status_materi"`
}

func (TUnduhDokumentasi) TableName() string { return "t_unduh_dokumentasi" }

type TUnduhMateri struct {
	NoMateri     int     `gorm:"column:no_materi;primaryKey;autoIncrement"`
	JenisUjian   *int    `gorm:"column:jenis_ujian"`
	Topik        *string `gorm:"column:topik"`
	FileName     *string `gorm:"column:file_name"`
	LinkURL      *string `gorm:"column:link_url"`
	StatusMateri *int    `gorm:"column:status_materi"`
}

func (TUnduhMateri) TableName() string { return "t_unduh_materi" }

type TUnduhPeraturan struct {
	NoMateri     int     `gorm:"column:no_materi;primaryKey;autoIncrement"`
	JenisUjian   *int    `gorm:"column:jenis_ujian"`
	Topik        *string `gorm:"column:topik"`
	FileName     *string `gorm:"column:file_name"`
	LinkURL      *string `gorm:"column:link_url"`
	StatusMateri *int    `gorm:"column:status_materi"`
}

func (TUnduhPeraturan) TableName() string { return "t_unduh_peraturan" }

type TandaTangan struct {
	ID      int    `gorm:"column:id;primaryKey;autoIncrement"`
	NamaTtd string `gorm:"column:nama_ttd"`
	Jabatan string `gorm:"column:jabatan"`
	Ttd     string `gorm:"column:ttd"`
	Status  int    `gorm:"column:status"`
}

func (TandaTangan) TableName() string { return "tanda_tangan" }

type TandaTangan2 struct {
	ID      int    `gorm:"column:id;primaryKey;autoIncrement"`
	NamaTtd string `gorm:"column:nama_ttd"`
	Jabatan string `gorm:"column:jabatan"`
	Ttd     string `gorm:"column:ttd"`
	Status  int    `gorm:"column:status"`
}

func (TandaTangan2) TableName() string { return "tanda_tangan2" }

type TemplateSertifikat struct {
	ID         int       `gorm:"column:id;primaryKey;autoIncrement"`
	Judul      string    `gorm:"column:judul"`
	Pengajar   string    `gorm:"column:pengajar"`
	Ttd1       int       `gorm:"column:ttd_1"`
	Ttd2       int       `gorm:"column:ttd_2"`
	Logo1      int       `gorm:"column:logo_1"`
	Logo2      int       `gorm:"column:logo_2"`
	Background int       `gorm:"column:background"`
	Status     int       `gorm:"column:status"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime:false"`
}

func (TemplateSertifikat) TableName() string { return "template_sertifikat" }

type Ujian struct {
	Noujian        string    `gorm:"column:noujian;primaryKey"`
	UID            *string   `gorm:"column:uid"`
	Ujianke        int       `gorm:"column:ujianke"`
	Tanggal        time.Time `gorm:"column:tanggal"`
	Status         string    `gorm:"column:status"` // enum('AKTIF','SELESAI')
	KdPelajaran    string    `gorm:"column:kd_pelajaran"`
	Kelas          string    `gorm:"column:kelas"` // enum('I','II','III')
	JenisUjian     int       `gorm:"column:jenis_ujian"`
	KeputusanLulus string    `gorm:"column:keputusan_lulus"` // enum('LULUS','GAGAL','BELUM')
	Jenis          string    `gorm:"column:jenis"`
}

func (Ujian) TableName() string { return "ujian" }

type UjianDetail struct {
	ID      int     `gorm:"column:id;primaryKey;autoIncrement"`
	Noujian *string `gorm:"column:noujian"`
	Kelas   int     `gorm:"column:kelas"`
	KdSoal  *string `gorm:"column:kd_soal"`
	Jawab   *string `gorm:"column:jawab"`
	No      int     `gorm:"column:no"`
}

func (UjianDetail) TableName() string { return "ujian_detail" }

type Ujianhasil struct {
	No          int       `gorm:"column:no;primaryKey;autoIncrement"`
	Noujian     *string   `gorm:"column:noujian"`
	KdPelajaran *string   `gorm:"column:kd_pelajaran"`
	Jumbenar    int       `gorm:"column:jumbenar"`
	JumlahSoal  int       `gorm:"column:jumlah_soal"`
	Nilai       int       `gorm:"column:nilai"`
	TglAmbil    time.Time `gorm:"column:tgl_ambil"`
}

func (Ujianhasil) TableName() string { return "ujianhasil" }

type UserEditor struct {
	IDEditor    int     `gorm:"column:id_editor;primaryKey;autoIncrement"`
	Nama        *string `gorm:"column:nama"`
	Username    *string `gorm:"column:username"`
	Password    *string `gorm:"column:password" json:"-"`
	Statusaktif *string `gorm:"column:statusaktif"` // enum('true','false')
}

func (UserEditor) TableName() string { return "user_editor" }

type UserInvestor struct {
	IDInvestor  int    `gorm:"column:id_investor;primaryKey;autoIncrement"`
	Nama        string `gorm:"column:nama"`
	Email       string `gorm:"column:email"`
	NoTelp      string `gorm:"column:no_telp"`
	Username    string `gorm:"column:username"`
	Password    string `gorm:"column:password" json:"-"`
	Statusaktif string `gorm:"column:statusaktif"` // enum('true','false')
}

func (UserInvestor) TableName() string { return "user_investor" }

type Vidcon struct {
	IDVidcon     int        `gorm:"column:id_vidcon;primaryKey;autoIncrement"`
	Title        *string    `gorm:"column:title"`
	JenisUjianID *string    `gorm:"column:jenis_ujian_id"`
	IDKelas      *string    `gorm:"column:id_kelas"`
	IDG          string     `gorm:"column:idg"`
	Status       string     `gorm:"column:status"` // enum('Sudah','Belum')
	Jadwal       *time.Time `gorm:"column:jadwal"`
	Code         *string    `gorm:"column:code"`
}

func (Vidcon) TableName() string { return "vidcon" }

type VidconSubmit struct {
	IDVidconSubmit int        `gorm:"column:id_vidcon_submit;primaryKey;autoIncrement"`
	IDVidcon       *int       `gorm:"column:id_vidcon"`
	UID            *string    `gorm:"column:uid"`
	Masuk          *time.Time `gorm:"column:masuk"`
	Keluar         *time.Time `gorm:"column:keluar"`
}

func (VidconSubmit) TableName() string { return "vidcon_submit" }

type Video struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	NamaVideo string    `gorm:"column:nama_video"`
	Banner    string    `gorm:"column:banner"`
	Title     string    `gorm:"column:title"`
	Tanggal   time.Time `gorm:"column:tanggal"`
	Status    string    `gorm:"column:status"` // enum('NO','YES')
	Type      string    `gorm:"column:type"`
	Jenis     int       `gorm:"column:jenis"`
}

func (Video) TableName() string { return "video" }

type Waktu struct {
	ID        int        `gorm:"column:id;primaryKey;autoIncrement"`
	UID       string     `gorm:"column:uid"`
	StartTime time.Time  `gorm:"column:start_time"`
	EndTime   *time.Time `gorm:"column:end_time"`
	Waktu     *string    `gorm:"column:waktu"`
	Jam       *int       `gorm:"column:jam"`
	Menit     *int       `gorm:"column:menit"`
	Detik     *int       `gorm:"column:detik"`
	IP        *string    `gorm:"column:IP"`
}

func (Waktu) TableName() string { return "waktu" }

type Youtube struct {
	IDYoutube int        `gorm:"column:id_youtube;primaryKey;autoIncrement"`
	Nama      *string    `gorm:"column:nama"`
	Link      *string    `gorm:"column:link"`
	Status    *string    `gorm:"column:status"` // enum('Aktif','Tidak Aktif')
	Start     *time.Time `gorm:"column:start"`
	Finish    *time.Time `gorm:"column:finish"`
}

func (Youtube) TableName() string { return "youtube" }
