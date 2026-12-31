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
    "os"              
    "path/filepath"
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

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
        // 1. Bütün dosya belleğe okunmaktadır → openat, read × n, close
        veri, err := os.ReadFile(filepath.Join(d.klasor, "vektor.dat"))
        if errors.Is(err, os.ErrNotExist) {
                return nil, nil // henüz hiç kayıt yok
        }
        if err != nil {
                return nil, err
        }

        // 2. Tamsayı bölmesi, sondaki yarım kaydı saymamaktadır.
        adet := len(veri) / vektorKayit

        // 3. Her kayıt için sorguyla iç çarpım hesaplanmaktadır.
        sonuclar := make([]vektor.Sonuc, 0, adet)
        for i := 0; i < adet; i++ {
                kayit := veri[i*vektorKayit : (i+1)*vektorKayit]
                id := binary.LittleEndian.Uint64(kayit[:8])
                v, err := vektor.Coz(kayit[8:])
                if err != nil {
                        return nil, err
                }
                sonuclar = append(sonuclar, vektor.Sonuc{ID: id, Skor: vektor.IcCarpim(sorgu, v)})
        }
st
        // 4. Skora göre sıralanıp ilk k tanesi döndürülmektedir.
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
