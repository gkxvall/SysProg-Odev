package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"encoding/binary" // LittleEndian
	"fmt"             // Errorf
	"math"            // Float32frombits
	"os"              // File
	"sync"            // RWMutex
	"syscall"         // Mmap, Munmap

	"vektordeposu/vektor" // Bayt, Boyut, Sonuc
)

// vektorKayit, vektor.dat'taki bir kaydın bayt uzunluğudur: 8 (id) + 1536 (vektör) = 1544.
const vektorKayit = 8 + vektor.Bayt

// enAzKapasite, eşlemede en az kaç kayıtlık yer ayrılacağıdır (yaklaşık 1,5 MB).
const enAzKapasite = 1024

// DiskDepo iki bölümden oluşmaktadır:
//
//	KAYIT VE KURTARMA  AcDiskDepo, Kaydet, Getir, Sayi, Kapat          (henüz yazılmadı)
//	ARAMA              haritaAc, yerAc, yayinla, haritaKapat, Ara      (hazır)
//
// Kayıt bölümü, arama bölümünü şu dört noktada çağırmalıdır:
//
//	AcDiskDepo  → vektF'i açar, kurtarmayı bitirir, sonra haritaAc(kayıt sayısı)
//	Kaydet      → yazmadan ÖNCE yerAc(), her şey bittikten SONRA yayinla()
//	Kapat       → dosyaları kapatmadan önce haritaKapat()
//
// Arama bölümü de kayıt bölümünden yalnızca Getir'i çağırmaktadır.
type DiskDepo struct {
	klasor string
	// TODO (kayıt): metin.dat, id → ofset haritası ve bunların kilitleri.

	// vektF, vektor.dat'tır. AcDiskDepo açmalıdır; mmap için okuma izni gereklidir (O_RDWR).
	vektF *os.File

	// haritaMu, aşağıdaki üç alanı korumaktadır. Yalnızca çok kısa süre tutulmaktadır
	// (tarama sırasında tutulmaz); böylece Kaydet süren aramaları beklememektedir.
	haritaMu sync.RWMutex
	harita   []byte   // vektor.dat'ın mmap edilmiş hâli; yedek yer nedeniyle dosyadan uzun olabilir
	adet     int      // aranabilir kayıt sayısı; Ara yalnızca ilk adet kaydı okumaktadır
	eskiler  [][]byte // büyüme sonrası eski eşlemeler; süren aramalar okuyor olabilir

	// aramaMu, her arama boyunca okuma kilidiyle tutulmaktadır. Yazma kilidini yalnızca
	// haritaKapat alır: munmap, bütün aramalar bittikten sonra yapılmalıdır.
	aramaMu sync.RWMutex
}

// ---------------------------------------------------------------------------
// KAYIT VE KURTARMA (henüz yazılmadı)
// ---------------------------------------------------------------------------

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
//
// Aramayla bağlantısı: kurtarma bitip vektor.dat'ta yalnızca tam ve geçerli
// kayıtlar kaldıktan sonra d.haritaAc(kayıtSayısı) çağrılmalıdır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	// TODO
	return nil, ErrYapilmadi
}

// Kaydet, kaydı iki dosyaya da fsync ile yazmaktadır.
//
// Aramayla bağlantısı (aynı anda tek bir Kaydet yazacak biçimde, kendi kilidi altında):
//
//  1. d.yerAc()                       hata verirse hiçbir şey yazılmadan dönülmelidir
//  2. metin.dat'a ekle → fsync
//  3. vektor.dat'a ekle → fsync
//  4. id → ofset haritasına ekle      Getir artık bu id'yi bulabilmelidir
//  5. d.yayinla()                     EN SON: kayıt bu andan sonra aramada görünmektedir
//
// 4 ile 5 yer değiştirirse Ara, metni henüz bulunamayan bir id döndürebilir.
func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// TODO
	return ErrYapilmadi
}

// Getir, id'nin metnini döndürmektedir. Ara, bulduğu her kayıt için bunu çağırmaktadır.
func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	return "", false, ErrYapilmadi
}

// Sayi, depodaki kayıt sayısıdır. Her kalp atışında çağrıldığı için uzun süre
// kilit beklememelidir (ör. fsync sırasında tutulan bir kilidi).
func (d *DiskDepo) Sayi() int {
	// TODO
	return 0
}

// Kapat, depoyu kapatmaktadır.
//
// Aramayla bağlantısı: dosyalar kapatılmadan önce d.haritaKapat() çağrılmalıdır.
func (d *DiskDepo) Kapat() error {
	// TODO: haritaKapat, close
	return nil
}

// ---------------------------------------------------------------------------
// ARAMA: vektor.dat'ın mmap ile belleğe eşlenmesi ve brute-force arama
// ---------------------------------------------------------------------------
//
// Eşleme nasıl büyümektedir?
//
//	dosya:   [kayıt 0][kayıt 1][kayıt 2]
//	eşleme:  [kayıt 0][kayıt 1][kayıt 2][   yedek yer   ]
//	                                    ↑ adet = 3
//
// Eşleme baştan dosyadan uzun kurulmaktadır. Dosyanın sonuna write ile eklenen kayıt,
// MAP_SHARED sayesinde yeni bir mmap gerekmeden yedek yerde görünmektedir. Yedek yer
// bitince iki kat büyük yeni bir eşleme kurulmaktadır. Dosyada karşılığı olmayan
// sayfalara dokunmak SIGBUS ile süreci öldürür; bu yüzden adet'in ötesi okunmamaktadır.
//
// Arama sürerken büyüme neden güvenlidir?
//
// Ara, başlarken eşlemenin ve adet'in o anki değerini alıp yalnızca onları kullanmaktadır.
// Büyümede eski eşleme hemen kaldırılmamakta, kapanışa kadar saklanmaktadır; kaldırılsaydı
// onu okuyan arama SIGSEGV ile bütün düğümü çökertirdi. Saklamanın maliyeti azdır: bütün
// eşlemeler aynı sayfa önbelleğini gösterir (verinin kopyası oluşmaz) ve boyutlar iki kat
// arttığı için eskilerin toplam uzunluğu sonuncununkinden kısadır.

// haritaAc, vektor.dat'ı yedek yerle birlikte belleğe eşlemektedir. Açılışta bir
// kez, kurtarma bittikten sonra çağrılmalıdır. adet, dosyadaki tam kayıt sayısıdır
// (boş dosyada 0). Eşleme uzunluğu hiçbir zaman 0 olmadığı için boş dosya sorun
// çıkarmamaktadır (0 uzunlukla mmap EINVAL verirdi).
func (d *DiskDepo) haritaAc(adet int) error {
	d.haritaMu.Lock()
	defer d.haritaMu.Unlock()

	// Dosya beklenenden kısaysa sonraki aramalar SIGBUS ile ölürdü; şimdi hata verilmektedir.
	st, err := d.vektF.Stat() // → fstat
	if err != nil {
		return err
	}
	if st.Size() < int64(adet)*vektorKayit {
		return fmt.Errorf("vektor.dat %d bayt, %d kayıt için kısa", st.Size(), adet)
	}
	if err := d.esle(max(2*adet, enAzKapasite)); err != nil {
		return err
	}
	d.adet = adet
	return nil
}

// esle, kapasite kayıtlık yeni bir eşleme kurmaktadır. Eski eşleme eskiler listesine
// konmakta, haritaKapat'ta kaldırılmaktadır. Hata olursa eskisi kullanılmaya devam eder.
// haritaMu yazma kilidiyle (Lock) tutulurken çağrılmalıdır.
func (d *DiskDepo) esle(kapasite int) error {
	yeni, err := syscall.Mmap(int(d.vektF.Fd()), 0, kapasite*vektorKayit, syscall.PROT_READ, syscall.MAP_SHARED) // → mmap
	if err != nil {
		return fmt.Errorf("mmap: %w", err)
	}
	if d.harita != nil {
		d.eskiler = append(d.eskiler, d.harita)
	}
	d.harita = yeni
	return nil
}

// yerAc, eşlemede bir kayıtlık daha yer olmasını sağlamaktadır; yer yoksa eşlemeyi
// iki katına çıkarmaktadır. İki katına çıkarmak, büyümenin seyrek olmasını sağlar:
// 1.000.000 kayda 1024'ten yaklaşık 10 büyümeyle ulaşılmaktadır.
//
// Kaydet, diske yazmadan ÖNCE çağırmalıdır; böylece hata olursa geri alınacak bir
// şey kalmamaktadır.
func (d *DiskDepo) yerAc() error {
	d.haritaMu.Lock()
	defer d.haritaMu.Unlock()
	if (d.adet+1)*vektorKayit <= len(d.harita) {
		return nil
	}
	return d.esle(max(2*d.adet, enAzKapasite))
}

// yayinla, vektor.dat'ın sonuna yazılmış kaydı aranabilir yapmaktadır. Kaydet'in son
// adımıdır; daha erken çağrılırsa Ara yarım ya da kalıcı olmayan bir kaydı okuyabilir.
func (d *DiskDepo) yayinla() {
	d.haritaMu.Lock()
	d.adet++
	d.haritaMu.Unlock()
}

// haritaKapat, süren aramaların bitmesini bekleyip bütün eşlemeleri kaldırmaktadır.
// İkinci kez çağrılması zararsızdır; sonraki aramalar boş sonuç vermektedir.
func (d *DiskDepo) haritaKapat() error {
	d.aramaMu.Lock() // süren aramalar bitene kadar bekler
	defer d.aramaMu.Unlock()
	d.haritaMu.Lock()
	defer d.haritaMu.Unlock()

	hepsi := d.eskiler
	if d.harita != nil {
		hepsi = append(hepsi, d.harita)
	}
	d.harita, d.eskiler, d.adet = nil, nil, 0
	var ilkHata error
	for _, m := range hepsi {
		if err := syscall.Munmap(m); err != nil && ilkHata == nil { // → munmap
			ilkHata = err
		}
	}
	return ilkHata
}

// Ara, sorguya en yakın k kaydı metinleriyle birlikte, iyiden kötüye sıralı
// döndürmektedir. Kaydet ile ve başka aramalarla aynı anda çağrılabilmektedir.
func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	sonuclar, err := d.enYakin(sorgu, k)
	if err != nil {
		return nil, err
	}
	// Metinler yalnızca kazanan k kayıt için okunmaktadır.
	for i := range sonuclar {
		metin, bulundu, err := d.Getir(sonuclar[i].ID)
		if err != nil {
			return nil, err
		}
		if !bulundu { // Kaydet'teki 4-5 sırası bozulmadıkça olamaz
			return nil, fmt.Errorf("id %d vektor.dat'ta var, metin.dat'ta yok", sonuclar[i].ID)
		}
		sonuclar[i].Metin = metin
	}
	return sonuclar, nil
}

// enYakin, bütün kayıtları tarayıp en yüksek skorlu k tanesini (metinsiz)
// döndürmektedir. Bütün skorları saklayıp sıralamak yerine yalnızca o ana kadarki en
// iyi k sonuç tutulmaktadır; bellek kullanımı kayıt sayısına bağlı değildir.
func (d *DiskDepo) enYakin(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	if len(sorgu) != vektor.Boyut {
		return nil, vektor.ErrBoyut
	}
	if k <= 0 {
		return nil, nil
	}

	d.aramaMu.RLock() // tarama bitene kadar haritaKapat eşlemeleri kaldıramaz
	defer d.aramaMu.RUnlock()

	// Eşlemenin ve adet'in o anki değeri alınmaktadır. Arama sürerken yayınlanan
	// kayıtlar bu aramada değil, sonraki aramalarda görünmektedir.
	d.haritaMu.RLock()
	harita, adet := d.harita, d.adet
	d.haritaMu.RUnlock()

	enIyi := make([]vektor.Sonuc, 0, k) // her zaman iyiden kötüye sıralı
	for i := 0; i < adet; i++ {
		// Kopya yoktur: sayfa bellekte değilse ilk dokunuşta page fault ile gelmektedir.
		kayit := harita[i*vektorKayit : (i+1)*vektorKayit]
		s := vektor.Sonuc{ID: binary.LittleEndian.Uint64(kayit), Skor: skorla(sorgu, kayit[8:])}

		if len(enIyi) == k {
			if !dahaIyi(s, enIyi[k-1]) {
				continue // en kötüyü geçemedi
			}
			enIyi = enIyi[:k-1] // en kötü çıkarılmaktadır
		}
		// s sona eklenmekte, kendisinden kötü olanların önüne kaydırılmaktadır.
		enIyi = append(enIyi, s)
		for j := len(enIyi) - 1; j > 0 && dahaIyi(s, enIyi[j-1]); j-- {
			enIyi[j], enIyi[j-1] = enIyi[j-1], s
		}
	}
	return enIyi, nil
}

// skorla, sorgu ile eşlemedeki ham vektör baytlarının iç çarpımını hesaplamaktadır.
// vektor.Coz + vektor.IcCarpim ile aynı sonucu, ara dilim oluşturmadan vermektedir.
func skorla(sorgu []float32, b []byte) float32 {
	var t float32
	for i, x := range sorgu {
		t += x * math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return t
}

// dahaIyi, sıralama kuralıdır: yüksek skor önce, eşitlikte küçük id önce
// (vektor.EnIyiK ile aynı; sonuçlar her çalıştırmada aynı sırada çıkmaktadır).
func dahaIyi(a, b vektor.Sonuc) bool {
	if a.Skor != b.Skor {
		return a.Skor > b.Skor
	}
	return a.ID < b.ID
}
