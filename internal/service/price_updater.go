package service

import (
	"context"
	"invest-search/internal/repository"
	"log"
	"time"
)

type PriceFetcher interface {
	GetCurrentPrice(ctx context.Context, itemName string) (float64, error)
}

type PriceUpdater struct {
	repo         repository.InvestSearch
	PriceFetcher PriceFetcher
	interval     time.Duration
	cancel       context.CancelFunc
}

func NewPriceUpdater(repo repository.InvestSearch, fetcher PriceFetcher, interval time.Duration) *PriceUpdater {

	return &PriceUpdater{
		repo:         repo,
		PriceFetcher: fetcher,
		interval:     interval,
	}

}

func (pu *PriceUpdater) Start(ctx context.Context) {

	ticker := time.NewTicker(pu.interval)

	defer ticker.Stop()

	log.Printf("Фоновый воркер обновления цен успешно запущен с интервалом %v", pu.interval)

	for {

		select {
		case <-ctx.Done():
			log.Println("Фоновый воркер обновления цен отсановлен")
			return
		case <-ticker.C:
			log.Println("Начало обновления цен...")

			if purchases, err := pu.repo.GetAllActive(ctx, 1); err != nil {
				log.Printf("Ошибка обновления цен %v", err)
			} else {
				for _, p := range purchases {

					newPrice, err := pu.PriceFetcher.GetCurrentPrice(ctx, p.ItemName)
					if err != nil {
						log.Printf("Wrong get price for %s: %v", p.ItemName, err)
						continue
					}
					err = pu.repo.UpdateCurrentPrice(ctx, p.ID, newPrice)
					if err != nil {
						log.Printf("Wrong save price for %s: %v", p.ItemName, err)
						continue
					}

					log.Printf("Цена для %s успешно обновлена", p.ItemName)

					time.Sleep(100 * time.Millisecond)
				}
			}
		}

	}

}

func (pu *PriceUpdater) Stop(ctx context.Context) {

	if pu.cancel != nil {
		log.Println("Вызван метод Stop() для PriceUpdater, отправляем сигнал отмены...")
		pu.cancel()
	}

}
