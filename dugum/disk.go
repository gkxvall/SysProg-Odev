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
	"encoding/binary"
    "fmt"              
    "os"
	"syscall"
	"vektordeposu/vektor" // Sonuc
)

type DiskDepo struct {
	klasor string
	// TODO: açık dosyalar, id → ofset haritası, mmap edilmiş bölge, kilitler...
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// TODO
	return ErrYapilmadi
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	return "", false, ErrYapilmadi
}

// vektorKayit, vektor.dat'taki bir kaydın bayt uzunluğudur: 8 (id) + 1536 (vektör) = 1544.
const vektorKayit = 8 + vektor.Bayt

type DiskDepo struct {
        klasor string
        // TODO: metin.dat, id → ofset haritası, kilitler...

        // Arama
        vektF  *os.File // vektor.dat
        harita []byte   // vektor.dat'ın mmap edilmiş hâli (boş depoda nil)
        adet   int      // aranabilir kayıt sayısı
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
        sonuclar := make([]vektor.Sonuc, 0, d.adet)
        for i := 0; i < d.adet; i++ {
                // Kopya yoktur: sayfalar ilk dokunuşta page fault ile gelmektedir.
                kayit := d.harita[i*vektorKayit : (i+1)*vektorKayit]
                id := binary.LittleEndian.Uint64(kayit[:8])
                v, err := vektor.Coz(kayit[8:])
                if err != nil {
                        return nil, err
                }
                sonuclar = append(sonuclar, vektor.Sonuc{ID: id, Skor: vektor.IcCarpim(sorgu, v)})
        }
        return vektor.EnIyiK(sonuclar, k), nil
}

func (d *DiskDepo) Sayi() int {
	// TODO
	return 0
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close
	return nil
}

// haritaAc, vektor.dat'ın ilk adet kaydını belleğe eşlemektedir. Açılışta,
// kurtarma bittikten sonra çağrılmalıdır.
func (d *DiskDepo) haritaAc(adet int) error {
        if adet == 0 {
                return nil // uzunluk 0 ile mmap EINVAL vermektedir; harita nil kalmaktadır
        }
        boy := adet * vektorKayit

        // Dosya sonundan ötesine dokunmak SIGBUS ile süreci öldürür; boyut önceden denetlenmektedir.
        st, err := d.vektF.Stat() // → fstat
        if err != nil {
                return err
        }
        if st.Size() < int64(boy) {
                return fmt.Errorf("vektor.dat %d bayt, %d kayıt için %d bayt gerekiyor", st.Size(), adet, boy)
        }

        m, err := syscall.Mmap(int(d.vektF.Fd()), 0, boy, syscall.PROT_READ, syscall.MAP_SHARED) // → mmap
        if err != nil {
                return fmt.Errorf("mmap: %w", err)
        }
        d.harita, d.adet = m, adet
        return nil
}

// haritaKapat, eşlemeyi kaldırmaktadır. İkinci kez çağrılması zararsızdır.
func (d *DiskDepo) haritaKapat() error {
        if d.harita == nil {
                return nil
        }
        m := d.harita
        d.harita, d.adet = nil, 0
        return syscall.Munmap(m) // → munmap
}
