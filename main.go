package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var tarihGosterme bool = true
var aciklamaGosterme bool = true

func main() {
	for i := 0; i < len(os.Args); i++ {
		if os.Args[i] == "-date" {
			tarihGosterme = false
		}
		if os.Args[i] == "-description" {
			aciklamaGosterme = false
		}
	}

	for {
		fmt.Println("\n======================")
		fmt.Println("WEB SCRAPER PROGRAMI")
		fmt.Println("======================")

		if !tarihGosterme {
			fmt.Println("[FILTRE: Tarih gosterilmeyecek]")
		}
		if !aciklamaGosterme {
			fmt.Println("[FILTRE: Aciklama gosterilmeyecek]")
		}

		fmt.Println("\nHangi siteyi secmek istersiniz?")
		fmt.Println("-1) The Hacker News")
		fmt.Println("-2) Go Blog")
		fmt.Println("-3) Cloudflare Blog")
		fmt.Println("-4) Cikis")
		fmt.Print("\nSeciminiz: ")

		reader := bufio.NewReader(os.Stdin)
		secim, _ := reader.ReadString('\n')
		secim = strings.TrimSpace(secim)

		if secim == "-1" || secim == "1" {
			fmt.Println("\nThe Hacker News'den veriler çekiliyor...")

			resp, err := http.Get("https://thehackernews.com/")
			if err != nil {
				fmt.Println("Hata olustu:", err)
				continue
			}

			doc, err := goquery.NewDocumentFromReader(resp.Body)
			resp.Body.Close()
			if err != nil {
				fmt.Println("Parse hatasi:", err)
				continue
			}

			os.Mkdir("output", 0755)
			t := time.Now()
			dosyaAdi := fmt.Sprintf("output/thehackernews_%d%02d%02d_%02d%02d%02d.txt",
				t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
			dosya, _ := os.Create(dosyaAdi)

			dosya.WriteString("KAYNAK: The Hacker News\n")
			dosya.WriteString("URL: https://thehackernews.com/\n")
			dosya.WriteString("TARIH: " + t.Format("02-01-2006 15:04:05") + "\n")
			dosya.WriteString("=====================================\n\n")

			count := 0

			doc.Find("div.body-post.clear").Each(func(i int, s *goquery.Selection) {
				count++

				baslik := s.Find("h2.home-title").Text()
				baslik = strings.TrimSpace(baslik)
				baslik = strings.ReplaceAll(baslik, "\n", " ")
				baslik = strings.ReplaceAll(baslik, "\t", " ")

				aciklama := s.Find("div.home-desc").Text()
				aciklama = strings.TrimSpace(aciklama)
				aciklama = strings.ReplaceAll(aciklama, "\n", " ")
				aciklama = strings.ReplaceAll(aciklama, "\t", " ")

				tarih := s.Find("span.h-datetime").Text()
				tarih = strings.TrimSpace(tarih)

				if baslik != "" {
					dosya.WriteString(fmt.Sprintf("HABER %d:\n", count))
					dosya.WriteString("Baslik: " + baslik + "\n")

					if tarihGosterme && tarih != "" {
						dosya.WriteString("Tarih: " + tarih + "\n")
					}

					if aciklamaGosterme && aciklama != "" {
						dosya.WriteString("Aciklama: " + aciklama + "\n")
					}

					dosya.WriteString("-------------------------------------\n\n")
				}
			})

			dosya.Close()
			fmt.Printf("Basarili! %d haber %s dosyasina kaydedildi.\n", count, dosyaAdi)

		} else if secim == "-2" || secim == "2" {
			fmt.Println("\nGo Blog'dan veriler cekiliyor...")

			resp, err := http.Get("https://go.dev/blog/")
			if err != nil {
				fmt.Println("Hata:", err)
				continue
			}

			doc, _ := goquery.NewDocumentFromReader(resp.Body)
			resp.Body.Close()

			os.Mkdir("output", 0755)
			simdi := time.Now()
			dosyaIsmi := fmt.Sprintf("output/goblog_%d%02d%02d_%02d%02d%02d.txt",
				simdi.Year(), simdi.Month(), simdi.Day(),
				simdi.Hour(), simdi.Minute(), simdi.Second())
			f, _ := os.Create(dosyaIsmi)

			f.WriteString("KAYNAK: Go Blog\n")
			f.WriteString("URL: https://go.dev/blog/\n")
			f.WriteString("OLUSTURMA ZAMANI: " + simdi.Format("02/01/2006 15:04:05") + "\n")
			f.WriteString("=====================================\n\n")

			sayi := 0

			doc.Find("div#blogindex p.blogtitle").Each(func(idx int, sel *goquery.Selection) {
				sayi = sayi + 1

				title := sel.Find("a").Text()
				title = strings.TrimSpace(title)
				title = strings.ReplaceAll(title, "\n", " ")

				date := sel.Find("span.date").Text()
				date = strings.TrimSpace(date)

				desc := sel.NextFiltered("p.blogsummary").Text()
				desc = strings.TrimSpace(desc)
				desc = strings.ReplaceAll(desc, "\n", " ")

				if len(title) > 0 {
					f.WriteString(fmt.Sprintf("YAZI %d:\n", sayi))
					f.WriteString("Baslik: " + title + "\n")

					if tarihGosterme == true && date != "" {
						f.WriteString("Tarih: " + date + "\n")
					}

					if aciklamaGosterme == true && desc != "" {
						f.WriteString("Ozet: " + desc + "\n")
					}

					f.WriteString("-------------------------------------\n\n")
				}
			})

			f.Close()
			fmt.Printf("Tamamlandi! %d yazi kaydedildi -> %s\n", sayi, dosyaIsmi)

		} else if secim == "-3" || secim == "3" {
			fmt.Println("\nCloudflare Blog veri cekiliyor...")

			client := &http.Client{}
			req, _ := http.NewRequest("GET", "https://blog.cloudflare.com/", nil)
			response, err := client.Do(req)

			if err != nil {
				fmt.Println("Baglanti hatasi:", err)
				continue
			}

			document, _ := goquery.NewDocumentFromReader(response.Body)
			response.Body.Close()

			os.Mkdir("output", 0755)

			zaman := time.Now()
			fileName := "output/cloudflare_"
			fileName = fileName + fmt.Sprintf("%d", zaman.Year())
			fileName = fileName + fmt.Sprintf("%02d", int(zaman.Month()))
			fileName = fileName + fmt.Sprintf("%02d_", zaman.Day())
			fileName = fileName + fmt.Sprintf("%02d", zaman.Hour())
			fileName = fileName + fmt.Sprintf("%02d", zaman.Minute())
			fileName = fileName + fmt.Sprintf("%02d", zaman.Second())
			fileName = fileName + ".txt"

			file, _ := os.Create(fileName)

			file.WriteString("=== CLOUDFLARE BLOG ===\n")
			file.WriteString("Adres: https://blog.cloudflare.com/\n")
			file.WriteString("Cekme Zamani: " + zaman.String() + "\n")
			file.WriteString("=====================================\n\n")

			toplam := 0

			document.Find("main#main-body article").Each(func(num int, item *goquery.Selection) {
				toplam++

				h2 := item.Find("a[data-testid='post-title'] h2").Text()
				h2 = strings.TrimSpace(h2)
				h2 = strings.ReplaceAll(h2, "\n", " ")
				h2 = strings.ReplaceAll(h2, "\r", "")

				dt := item.Find("p[data-testid='post-date']").Text()
				dt = strings.TrimSpace(dt)

				content := item.Find("p[data-testid='post-content']").Text()
				content = strings.TrimSpace(content)
				content = strings.ReplaceAll(content, "\n", " ")
				content = strings.ReplaceAll(content, "\r", "")

				if h2 != "" && content != "" {
					file.WriteString(fmt.Sprintf("[%d] ", toplam) + h2 + "\n")

					if tarihGosterme && len(dt) > 0 {
						file.WriteString("  Tarih: " + dt + "\n")
					}

					if aciklamaGosterme && len(content) > 0 {
						file.WriteString("  Icerik: " + content + "\n")
					}

					file.WriteString("\n")
				}
			})

			file.Close()
			fmt.Printf("TAMAM! Toplam %d makale bulundu ve %s'e yazildi\n", toplam, fileName)

		} else if secim == "-4" || secim == "4" {
			fmt.Println("\nProgram kapatiliyor...")
			fmt.Println("Gorusmek uzere!")
			break
		} else {
			fmt.Println("\nHatali secim! Lutfen -1, -2, -3 veya -4 girin.")
		}
	}
}
