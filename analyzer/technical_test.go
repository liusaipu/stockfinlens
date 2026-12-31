package analyzer

import (
	"math"
	"testing"
)

func flatCloses(n int, price float64) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = price
	}
	return closes
}

func klinesFromCloses(closes []float64) []TechnicalKline {
	klines := make([]TechnicalKline, len(closes))
	for i, c := range closes {
		klines[i] = TechnicalKline{Open: c, Close: c, High: c, Low: c, Volume: 1000}
	}
	return klines
}

func movingCloses(n int) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = 20 + 3*math.Sin(float64(i)/5) + math.Cos(float64(i)*1.7)
	}
	return closes
}

// 与 K 线图（UnifiedChart.tsx 的 calcRSI）使用同一公式：Wilder 平滑。
func TestRSI14MatchesChart(t *testing.T) {
	closes := movingCloses(120)
	const period = 14
	var gain, loss float64
	got := rsi14(closes)
	for i := 1; i < len(closes); i++ {
		diff := closes[i] - closes[i-1]
		up, down := math.Max(diff, 0), math.Max(-diff, 0)
		if i <= period {
			gain += up / period
			loss += down / period
		} else {
			gain = (gain*(period-1) + up) / period
			loss = (loss*(period-1) + down) / period
		}
		if i < period {
			if !math.IsNaN(got[i]) {
				t.Fatalf("RSI[%d] = %v, want NaN", i, got[i])
			}
			continue
		}
		if want := 100 - 100/(1+gain/loss); math.Abs(got[i]-want) > 1e-6 {
			t.Fatalf("RSI[%d] = %v, want %v", i, got[i], want)
		}
	}
}

func TestTechnicalStillPriceIsNeutral(t *testing.T) {
	for _, price := range []float64{0.05, 0.12, 9.99, 1031.315} {
		data := AnalyzeTechnical(klinesFromCloses(flatCloses(120, price)))
		if data.RSIStatus != "中性" || data.MACDStatus != "中性" || data.MAStatus != "均线缠绕" {
			t.Errorf("price %v: RSI %s, MACD %s, MA %s", price, data.RSIStatus, data.MACDStatus, data.MAStatus)
		}
	}
}

// 与 K 线图（UnifiedChart.tsx 的 calcEMA）使用同一公式：以首根 K 线为初值。
func TestMACDMatchesChart(t *testing.T) {
	chartEMA := func(data []float64, period int) []float64 {
		k := 2 / float64(period+1)
		result := []float64{data[0]}
		for _, v := range data[1:] {
			result = append(result, v*k+result[len(result)-1]*(1-k))
		}
		return result
	}
	closes := movingCloses(120)
	ema12, ema26 := chartEMA(closes, 12), chartEMA(closes, 26)
	dif := make([]float64, len(closes))
	for i := range dif {
		dif[i] = ema12[i] - ema26[i]
	}
	dea := chartEMA(dif, 9)
	line, signal, hist := macd(closes)
	for i := 33; i < len(closes); i++ {
		if math.Abs(line[i]-dif[i]) > 1e-9 {
			t.Fatalf("DIF[%d] = %v, want %v", i, line[i], dif[i])
		}
	}
	last := len(closes) - 1
	if math.Abs(signal[last]-dea[last]) > 1e-6 || math.Abs(hist[last]-(dif[last]-dea[last])) > 1e-6 {
		t.Errorf("DEA %v, hist %v, want %v, %v", signal[last], hist[last], dea[last], dif[last]-dea[last])
	}
}

func TestBollingerBands(t *testing.T) {
	closes := movingCloses(60)
	mid, upper, lower := bollinger(closes, 20, 2)
	var sum, square float64
	for _, v := range closes[40:] {
		sum += v / 20
	}
	for _, v := range closes[40:] {
		square += (v - sum) * (v - sum) / 20
	}
	band := 2 * math.Sqrt(square)
	if math.Abs(mid[59]-sum) > 1e-9 || math.Abs(upper[59]-sum-band) > 1e-9 || math.Abs(lower[59]-sum+band) > 1e-9 {
		t.Errorf("mid %v, upper %v, lower %v, want %v ± %v", mid[59], upper[59], lower[59], sum, band)
	}
}

func TestTechnicalMACDNeedsSignalLine(t *testing.T) {
	closes := make([]float64, 34)
	for i := range closes {
		closes[i] = 10 + float64(i)*0.1
	}
	if got := AnalyzeTechnical(klinesFromCloses(closes[:33])).MACDStatus; got != "数据不足" {
		t.Errorf("33 bars: MACD %s, want 数据不足", got)
	}
	line, signal, hist := macd(closes[:33])
	if score, _, _ := evaluateMomentum(line, signal, hist, flatCloses(33, 50), 32); score != 16 {
		t.Errorf("33 bars: momentum score %v, want 16 (neutral MACD 8 + neutral RSI 8)", score)
	}
	if got := AnalyzeTechnical(klinesFromCloses(closes)).MACDStatus; got == "数据不足" {
		t.Error("34 bars: MACD has no reading")
	}
}
