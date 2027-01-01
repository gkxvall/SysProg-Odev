package koordinator

import (
	"context" // Context
	"errors"  // New
	"slices"
	"sync"
	"time"
	"vektordeposu/kumepb"
	"vektordeposu/vektor" // Sonuc
)

// Yerlesim, kayıtların hangi düğümlerde saklanacağına karar veren ve kayıtları
// o düğümlerden geri toplayan katmandır. İstemci sunucusu (sunucu.go) yalnızca
// bu arayüzü kullanmaktadır; kume.conf'taki YERLESIM değeriyle seçilmektedir:
//
//	YERLESIM=basit   BasitYerlesim (basit_yerlesim.go): hazır, geçici
//	YERLESIM=shard   ShardYerlesim (aşağıda): ★ sizin yazacağınız
type Yerlesim interface {
	// Ekle, kaydı R düğüme yazmaktadır. nil döndüyse kayıt R düğümde fsync ile
	// yazılmış ve katalog da diske fsync ile yazılmıştır ("OK bir sözdür").
	// Hatalar: ErrVar, ErrYetersizKopya.
	Ekle(ctx context.Context, id uint64, metin string, v []byte) error

	// Getir, kaydın metnini kopyaların bulunduğu düğümlerden okumaktadır.
	// Hatalar: ErrBulunamadi (katalogda yok), ErrErisilemez (bütün kopyalar ölü).
	Getir(ctx context.Context, id uint64) (string, error)

	// Sor, soru vektörüne en yakın k kaydı bulmaktadır. cevapVeren/sorgulanan,
	// istemciye "RESULTS n 4/5" biçiminde bildirilmektedir.
	Sor(ctx context.Context, v []byte, k int) (sonuclar []vektor.Sonuc, cevapVeren, sorgulanan int, err error)

	// Toplam, katalogdaki kayıt sayısıdır (STATS çıktısının TOPLAM satırı).
	Toplam() int
}

var (
	ErrVar           = errors.New("VAR")
	ErrYetersizKopya = errors.New("YETERSIZ_KOPYA")
	ErrBulunamadi    = errors.New("NOT_FOUND")
	ErrErisilemez    = errors.New("ERISILEMEZ")
	ErrYapilmadi     = errors.New("henüz yazılmadı")
)

// ★★★ BURADAN SONRASI SİZİN YAZACAĞINIZ KISIMDIR (Görev B: shard koordinasyonu) ★★★
//
// ShardYerlesim, kayıtları shard'lara bölmekte ve her shard'ı R düğümde
// saklamaktadır. Ayrıntılar ödev dokümanının "Görev B" bölümündedir. Özet:
//
//   - Shard haritası: hangi shard hangi düğümlerde? Shard sayısını, id → shard
//     eşlemesini ve yeni katılan düğümlerin nasıl kullanılacağını kurgulayınız.
//     Yük dengesi ölçütü: 10.000 ADD sonrasında her düğümdeki kayıt sayısı
//     ortalamanın ±%20'si içinde olmalıdır.
//   - Ekle: id katalogda varsa ErrVar. Aynı id için eşzamanlı iki Ekle'den yalnızca
//     biri başarılı olmalıdır. R düğüme Kaydet isteklerini PARALEL gönderiniz
//     (zaman aşımı 3 sn); başarısız olanların yerine başka canlı düğüm deneyiniz.
//     R onay toplanamazsa ErrYetersizKopya. R onay geldiyse katalog.log'a ekleyiniz
//     → fsync → nil.
//   - Katalog: katalog.log yalnızca sona ekleme ile yazılmaktadır, biçimi sizin
//     tasarımınızdır. Koordinatör kill -9 ile öldürülüp yeniden başlatıldığında
//     katalog diskten yüklenmelidir. Katalogda olmayan bir id, bir düğümde bulunsa
//     bile hiçbir cevapta görünmemelidir.
//   - Getir: kopyaları sırayla deneyiniz (canlılar önce, her biri 1 sn zaman aşımı).
//     Hiçbiri cevap vermezse ErrErisilemez.
//   - Sor: bütün canlı düğümlere PARALEL sorunuz (zaman aşımı 2 sn), sonuçları
//     birleştiriniz, aynı id'yi bir kez sayınız, katalogda olmayanları atınız,
//     en iyi k taneyi döndürünüz (vektor.EnIyiK hazırdır).
//
// Düğümlerin listesi ve onlara gRPC istemcisi kume.go'dadır:
// kume.CanliUyeler(), kume.Uye(id), kume.Istemci(id).

const shardSayisi = 120

type ShardYerlesim struct {
	kume     *Kume
	kopya    int    // R
	veri     string // katalog.log'un klasörü
	katalog  *Katalog
	haritaMu sync.Mutex
}

type KayitSonucu struct {
	// dugumlere paralel kayit sirasinda hata dondugunde hangi dugumden geldigini anlamak icin olusturuldu
	dugumID uint32
	err     error
}
type SorguSonucu struct {
	// dugumeSor sonucunda donen degerleri channelda tek paket halinde tasimak icin olusturuldu
	sonuclar []vektor.Sonuc
	err      error
}

// YeniShardYerlesim, katalogu diskten yükleyip yerleşimi hazırlamaktadır.
func YeniShardYerlesim(kume *Kume, kopya int, veri string) (*ShardYerlesim, error) {

	yeniKatalog, err := AcKatalog(veri) // katalogu diskten yukler yoksa olusturur
	if err != nil {
		return nil, err
	}
	return &ShardYerlesim{kume: kume, kopya: kopya, veri: veri, katalog: yeniKatalog}, nil

}

func (y *ShardYerlesim) Ekle(ctx context.Context, id uint64, metin string, v []byte) error {
	errBaslatEkle := y.katalog.BaslatEkle(id)
	if errBaslatEkle != nil {
		return errBaslatEkle
	}
	dugumIDListesi, ok := y.shardDugumleriniBul(id)
	if ok != nil {
		y.katalog.BitirEkle(id, nil, false)
		return ok
	}
	adayListesi := []uint32{}
	adayListesi = append(adayListesi, dugumIDListesi...)
	for _, uye := range y.kume.CanliUyeler() {
		if !slices.Contains(adayListesi, uye.ID) {
			adayListesi = append(adayListesi, uye.ID)
		}
	}
	yazanlar := []uint32{}
	chnl := make(chan KayitSonucu, len(adayListesi))

	for _, dugumID := range adayListesi[:y.kopya] {

		go func() {
			err := y.dugumeKaydet(ctx, dugumID, id, metin, v)
			chnl <- KayitSonucu{dugumID, err}
		}()
	}

	baslatilan := y.kopya
	for alinan := 0; alinan < baslatilan; alinan++ {
		sonuc := <-chnl
		if sonuc.err != nil {
			if baslatilan < len(adayListesi) {
				dugumID := adayListesi[baslatilan]
				go func() {
					err := y.dugumeKaydet(ctx, dugumID, id, metin, v)
					chnl <- KayitSonucu{dugumID, err}
				}()
				baslatilan++
			}
			continue
		}
		yazanlar = append(yazanlar, sonuc.dugumID)
		if len(yazanlar) == y.kopya {
			break
		}
	}

	if len(yazanlar) == y.kopya {
		return y.katalog.BitirEkle(id, yazanlar, true)
	}
	y.katalog.BitirEkle(id, nil, false)
	return ErrYetersizKopya
}

func (y *ShardYerlesim) Getir(ctx context.Context, id uint64) (string, error) {
	dugumler, VarMi := y.katalog.Kopyalar(id)
	if !VarMi {
		return "", ErrBulunamadi
	}
	siraliDugumler := []uint32{}
	for _, uye := range y.kume.CanliUyeler() {
		if slices.Contains(dugumler, uye.ID) {
			siraliDugumler = append(siraliDugumler, uye.ID)
		}
	}
	for _, dugum := range dugumler {
		if !slices.Contains(siraliDugumler, dugum) {
			siraliDugumler = append(siraliDugumler, dugum)
		}
	}

	for _, dugumID := range siraliDugumler {
		metin, err := y.dugumdenGetir(ctx, dugumID, id)
		if err != nil {
			continue
		}
		return metin, nil
	}
	return "", ErrErisilemez
}

func (y *ShardYerlesim) Sor(ctx context.Context, v []byte, k int) ([]vektor.Sonuc, int, int, error) {
	canlilar := y.kume.CanliUyeler()
	chnl := make(chan SorguSonucu, len(canlilar))
	for _, uye := range canlilar {
		go func() {
			liste, err := y.dugumeSor(ctx, uye.ID, v, k)
			chnl <- SorguSonucu{liste, err}
		}()
	}
	cevapVeren := 0
	hepsi := []vektor.Sonuc{}
	eklenenler := map[uint64]bool{}
	for i := 0; i < len(canlilar); i++ {
		sonuc := <-chnl
		if sonuc.err != nil {
			continue
		}
		cevapVeren++
		for _, s := range sonuc.sonuclar {
			if eklenenler[s.ID] {
				continue
			}
			if !y.katalog.VarMi(s.ID) {
				continue
			}
			hepsi = append(hepsi, s)
			eklenenler[s.ID] = true
		}
	}
	return vektor.EnIyiK(hepsi, k), cevapVeren, len(canlilar), nil

}

func (y *ShardYerlesim) Toplam() int {
	return y.katalog.Toplam()
}

func (y *ShardYerlesim) shardDugumleriniBul(id uint64) ([]uint32, error) {
	y.haritaMu.Lock()
	defer y.haritaMu.Unlock()
	shardNumarasi := uint32(id % shardSayisi)
	dugumler, mevcut := y.katalog.ShardDugumleri(shardNumarasi)
	if mevcut {
		return dugumler, nil
	}
	canlilar := y.kume.CanliUyeler()
	if len(canlilar) < y.kopya {
		return nil, ErrYetersizKopya
	}
	sira := int(shardNumarasi) % len(canlilar)
	dugumler = []uint32{}
	for i := 0; i <= y.kopya-1; i++ {
		index := (sira + i) % len(canlilar)
		dugumler = append(dugumler, canlilar[index].ID)
	}
	err := y.katalog.ShardEkle(shardNumarasi, dugumler)
	if err != nil {
		return nil, err
	}

	return dugumler, nil
}

// Kaydi tek bir dugume yazar
func (y *ShardYerlesim) dugumeKaydet(ctx context.Context, dugumID uint32, id uint64, metin string, v []byte) error {
	c, err := y.kume.Istemci(dugumID)
	if err != nil {
		return err
	}
	ctx, iptal := context.WithTimeout(ctx, 3*time.Second)
	defer iptal()
	_, err = c.Kaydet(ctx, &kumepb.KaydetIstek{Id: id, Metin: metin, Vektor: v})
	if err != nil {
		return err
	}
	return nil
}

// defer kullanmak icin dongu sorunu yasamadan getirmeyi ayiran bir func.  Kaydi tek bir dugumden okur.
func (y *ShardYerlesim) dugumdenGetir(ctx context.Context, dugumID uint32, id uint64) (string, error) {
	c, err := y.kume.Istemci(dugumID)
	if err != nil {
		return "", err
	}
	ctx, iptal := context.WithTimeout(ctx, time.Second)
	defer iptal()
	cevap, err := c.Getir(ctx, &kumepb.GetirIstek{Id: id})
	if err != nil {
		return "", err
	}
	if !cevap.Bulundu {
		return "", ErrBulunamadi
	}
	return cevap.Metin, nil
}

// Tek bir dugum den en iyi K sonucu dondurur en fazla 2 sn bekler.
func (y *ShardYerlesim) dugumeSor(ctx context.Context, dugumID uint32, v []byte, k int) ([]vektor.Sonuc, error) {

	c, err := y.kume.Istemci(dugumID)
	if err != nil {
		return nil, err
	}
	ctx, iptal := context.WithTimeout(ctx, 2*time.Second)
	defer iptal()
	cevap, errAra := c.Ara(ctx, &kumepb.AraIstek{Vektor: v, K: uint32(k)})
	if errAra != nil {
		return nil, errAra
	}
	sonuclar := []vektor.Sonuc{}
	for _, s := range cevap.Sonuclar {
		sonuclar = append(sonuclar, vektor.Sonuc{ID: s.Id, Skor: s.Skor, Metin: s.Metin})
	}

	return sonuclar, nil
}
