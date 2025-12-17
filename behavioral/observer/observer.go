// Package observer demonstrates the Observer pattern
//
// CHARACTERISTICS:
// - Defines one-to-many dependency between objects
// - When one object changes state, all dependents are notified
// - Also known as Publish-Subscribe pattern
//
// PURPOSE:
// Use Observer when:
// - Change to one object requires changing others (number unknown)
// - Object should notify other objects without assumptions about who they are
// - You need event handling system
//
// BENEFITS:
// - Loose coupling between subject and observers
// - Supports broadcast communication
// - Dynamic relationships (can add/remove observers at runtime)
// - Follows open/closed principle
//
// Reference: Channel-based pub-sub in Go
// Real-world examples: Event systems, data binding, stock tickers
package observer

import (
	"fmt"
	"sync"
)

// === Example 1: Event Publisher/Subscriber (Go idiomatic with channels) ===

// Event represents an event
type Event struct {
	Type string
	Data any
}

// EventPublisher publishes events to subscribers
type EventPublisher struct {
	subscribers []chan Event
	mu          sync.RWMutex
}

func NewEventPublisher() *EventPublisher {
	return &EventPublisher{
		subscribers: make([]chan Event, 0),
	}
}

func (p *EventPublisher) Subscribe() <-chan Event {
	p.mu.Lock()
	defer p.mu.Unlock()

	ch := make(chan Event, 10)
	p.subscribers = append(p.subscribers, ch)
	return ch
}

func (p *EventPublisher) Publish(event Event) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, ch := range p.subscribers {
		select {
		case ch <- event:
		default:
			// Channel full, skip
		}
	}
}

// === Example 2: Traditional Observer Pattern ===

// Observer interface
type Observer interface {
	Update(subject Subject)
	GetID() string
}

// Subject interface
type Subject interface {
	Attach(observer Observer)
	Detach(observer Observer)
	Notify()
}

// WeatherStation is a concrete subject
type WeatherStation struct {
	observers   []Observer
	temperature float64
	humidity    float64
	pressure    float64
	mu          sync.RWMutex
}

func NewWeatherStation() *WeatherStation {
	return &WeatherStation{
		observers: make([]Observer, 0),
	}
}

func (w *WeatherStation) Attach(observer Observer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.observers = append(w.observers, observer)
}

func (w *WeatherStation) Detach(observer Observer) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for i, obs := range w.observers {
		if obs.GetID() == observer.GetID() {
			w.observers = append(w.observers[:i], w.observers[i+1:]...)
			break
		}
	}
}

func (w *WeatherStation) Notify() {
	w.mu.RLock()
	observers := make([]Observer, len(w.observers))
	copy(observers, w.observers)
	w.mu.RUnlock()

	for _, observer := range observers {
		observer.Update(w)
	}
}

func (w *WeatherStation) SetMeasurements(temp, humidity, pressure float64) {
	w.mu.Lock()
	w.temperature = temp
	w.humidity = humidity
	w.pressure = pressure
	w.mu.Unlock()

	w.Notify()
}

func (w *WeatherStation) GetMeasurements() (float64, float64, float64) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.temperature, w.humidity, w.pressure
}

// CurrentConditionsDisplay is a concrete observer
type CurrentConditionsDisplay struct {
	id          string
	temperature float64
	humidity    float64
}

func NewCurrentConditionsDisplay(id string) *CurrentConditionsDisplay {
	return &CurrentConditionsDisplay{id: id}
}

func (d *CurrentConditionsDisplay) Update(subject Subject) {
	if ws, ok := subject.(*WeatherStation); ok {
		temp, humidity, _ := ws.GetMeasurements()
		d.temperature = temp
		d.humidity = humidity
		d.Display()
	}
}

func (d *CurrentConditionsDisplay) GetID() string {
	return d.id
}

func (d *CurrentConditionsDisplay) Display() string {
	return fmt.Sprintf("Current: %.1f°C, %.1f%% humidity", d.temperature, d.humidity)
}

// StatisticsDisplay calculates statistics
type StatisticsDisplay struct {
	id           string
	temperatures []float64
	mu           sync.Mutex
}

func NewStatisticsDisplay(id string) *StatisticsDisplay {
	return &StatisticsDisplay{
		id:           id,
		temperatures: make([]float64, 0),
	}
}

func (d *StatisticsDisplay) Update(subject Subject) {
	if ws, ok := subject.(*WeatherStation); ok {
		temp, _, _ := ws.GetMeasurements()
		d.mu.Lock()
		d.temperatures = append(d.temperatures, temp)
		d.mu.Unlock()
	}
}

func (d *StatisticsDisplay) GetID() string {
	return d.id
}

func (d *StatisticsDisplay) GetAverage() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(d.temperatures) == 0 {
		return 0
	}

	sum := 0.0
	for _, temp := range d.temperatures {
		sum += temp
	}
	return sum / float64(len(d.temperatures))
}

// === Example 3: Stock Market Observer ===

// Stock is the subject
type Stock struct {
	symbol    string
	price     float64
	observers []StockObserver
	mu        sync.RWMutex
}

type StockObserver interface {
	OnPriceChange(symbol string, oldPrice, newPrice float64)
}

func NewStock(symbol string, price float64) *Stock {
	return &Stock{
		symbol:    symbol,
		price:     price,
		observers: make([]StockObserver, 0),
	}
}

func (s *Stock) AddObserver(observer StockObserver) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observers = append(s.observers, observer)
}

func (s *Stock) SetPrice(newPrice float64) {
	s.mu.Lock()
	oldPrice := s.price
	s.price = newPrice
	observers := make([]StockObserver, len(s.observers))
	copy(observers, s.observers)
	s.mu.Unlock()

	// Notify observers
	for _, observer := range observers {
		observer.OnPriceChange(s.symbol, oldPrice, newPrice)
	}
}

func (s *Stock) GetPrice() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.price
}

// Trader observes stock prices
type Trader struct {
	name          string
	notifications []string
	mu            sync.Mutex
}

func NewTrader(name string) *Trader {
	return &Trader{
		name:          name,
		notifications: make([]string, 0),
	}
}

func (t *Trader) OnPriceChange(symbol string, oldPrice, newPrice float64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	change := newPrice - oldPrice
	msg := fmt.Sprintf("%s: %s changed %.2f (%.2f -> %.2f)",
		t.name, symbol, change, oldPrice, newPrice)
	t.notifications = append(t.notifications, msg)
}

func (t *Trader) GetNotifications() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string{}, t.notifications...)
}
