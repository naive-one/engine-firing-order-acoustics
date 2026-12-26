// Package acoustics computes internal-combustion engine primary firing
// frequencies, crankshaft harmonic orders, and 6-speed gear wheel-speed
// mappings for nine automotive powertrain layouts.
//
// Built as the open-source acoustic calculation and specification companion to
// RevDyno, a free browser car engine sound simulator:
//
//   - Interactive Online Car Engine Simulator: https://carenginesimulator.com/
//   - Cross-Plane & Flat-Plane V8 Simulator: https://carenginesimulator.com/v8-engine-simulator
//   - V10 Engine Sound Simulator: https://carenginesimulator.com/v10-engine-simulator
//   - V12 Engine Sound Simulator: https://carenginesimulator.com/v12-engine-simulator
//   - 4-Rotor Wankel Rotary Simulator: https://carenginesimulator.com/rotary-engine-simulator
//   - Engine Firing Order & Acoustics Guide: https://carenginesimulator.com/firing-order-guide
//   - 9-Engine Instant Soundboard: https://carenginesimulator.com/car-sound-simulator
//   - Daily Blind Engine Sound Quiz: https://carenginesimulator.com/engine-sound-quiz
package acoustics

import "math"

// EngineSpec describes the mechanical geometry, firing order, and gearing of
// an automotive engine architecture.
type EngineSpec struct {
	ID           string
	Name         string
	Layout       string
	Cylinders    int
	CycleDeg     float64
	FiringOrder  string
	IdleRPM      float64
	RedlineRPM   float64
	PeakHP       int
	PeakTorqueNm int
	GearRatios   [6]float64
	FinalDrive   float64
}

// HarmonicPeak represents a single crankshaft harmonic order frequency at a
// given engine speed.
type HarmonicPeak struct {
	Order     float64
	Frequency float64
}

var catalog = []EngineSpec{
	{
		ID:           "crossplane-v8",
		Name:         "5.0L Cross-Plane V8",
		Layout:       "90-deg V8",
		Cylinders:    8,
		CycleDeg:     720,
		FiringOrder:  "1-5-4-2-6-3-7-8",
		IdleRPM:      720,
		RedlineRPM:   7200,
		PeakHP:       465,
		PeakTorqueNm: 565,
		GearRatios:   [6]float64{3.24, 2.10, 1.42, 1.00, 0.81, 0.62},
		FinalDrive:   3.73,
	},
	{
		ID:           "flatplane-v8",
		Name:         "4.5L Flat-Plane V8",
		Layout:       "180-deg V8",
		Cylinders:    8,
		CycleDeg:     720,
		FiringOrder:  "1-5-3-7-4-8-2-6",
		IdleRPM:      950,
		RedlineRPM:   9000,
		PeakHP:       570,
		PeakTorqueNm: 540,
		GearRatios:   [6]float64{3.08, 2.18, 1.63, 1.28, 1.03, 0.84},
		FinalDrive:   4.10,
	},
	{
		ID:           "na-v10",
		Name:         "5.2L Naturally Aspirated V10",
		Layout:       "90-deg V10",
		Cylinders:    10,
		CycleDeg:     720,
		FiringOrder:  "1-6-5-10-2-7-3-8-4-9",
		IdleRPM:      920,
		RedlineRPM:   8700,
		PeakHP:       610,
		PeakTorqueNm: 560,
		GearRatios:   [6]float64{3.13, 2.05, 1.48, 1.16, 0.94, 0.78},
		FinalDrive:   4.05,
	},
	{
		ID:           "na-v12",
		Name:         "6.5L Naturally Aspirated V12",
		Layout:       "60-deg V12",
		Cylinders:    12,
		CycleDeg:     720,
		FiringOrder:  "1-7-5-11-3-9-6-12-2-8-4-10",
		IdleRPM:      900,
		RedlineRPM:   9200,
		PeakHP:       780,
		PeakTorqueNm: 720,
		GearRatios:   [6]float64{3.15, 2.18, 1.62, 1.27, 1.02, 0.82},
		FinalDrive:   3.91,
	},
	{
		ID:           "wankel-rotary",
		Name:         "2.6L 4-Rotor Wankel",
		Layout:       "4-Rotor Wankel",
		Cylinders:    4,
		CycleDeg:     360,
		FiringOrder:  "1-3-2-4 (90 deg)",
		IdleRPM:      1450,
		RedlineRPM:   10500,
		PeakHP:       700,
		PeakTorqueNm: 608,
		GearRatios:   [6]float64{3.21, 2.08, 1.45, 1.12, 0.90, 0.75},
		FinalDrive:   4.30,
	},
	{
		ID:           "turbo-i4",
		Name:         "2.0L Turbo Inline-4",
		Layout:       "Inline-4 Turbo",
		Cylinders:    4,
		CycleDeg:     720,
		FiringOrder:  "1-3-4-2",
		IdleRPM:      850,
		RedlineRPM:   7500,
		PeakHP:       380,
		PeakTorqueNm: 480,
		GearRatios:   [6]float64{3.36, 2.09, 1.47, 1.10, 0.87, 0.71},
		FinalDrive:   4.11,
	},
	{
		ID:           "flat6-boxer",
		Name:         "4.0L Flat-6 Boxer",
		Layout:       "180-deg Boxer-6",
		Cylinders:    6,
		CycleDeg:     720,
		FiringOrder:  "1-6-2-4-3-5",
		IdleRPM:      920,
		RedlineRPM:   9000,
		PeakHP:       510,
		PeakTorqueNm: 470,
		GearRatios:   [6]float64{3.12, 2.04, 1.48, 1.17, 0.96, 0.80},
		FinalDrive:   4.00,
	},
	{
		ID:           "diesel-i6",
		Name:         "6.7L Turbo Diesel I6",
		Layout:       "Inline-6 Diesel",
		Cylinders:    6,
		CycleDeg:     720,
		FiringOrder:  "1-5-3-6-2-4",
		IdleRPM:      650,
		RedlineRPM:   3400,
		PeakHP:       420,
		PeakTorqueNm: 1356,
		GearRatios:   [6]float64{3.75, 2.15, 1.42, 1.00, 0.78, 0.63},
		FinalDrive:   3.42,
	},
	{
		ID:           "supercharged-v8",
		Name:         "6.2L Supercharged V8",
		Layout:       "90-deg V8 Blower",
		Cylinders:    8,
		CycleDeg:     720,
		FiringOrder:  "1-8-4-3-6-5-7-2",
		IdleRPM:      750,
		RedlineRPM:   6500,
		PeakHP:       797,
		PeakTorqueNm: 959,
		GearRatios:   [6]float64{2.97, 2.07, 1.43, 1.00, 0.80, 0.63},
		FinalDrive:   3.70,
	},
}

// Engines returns a copy of all nine built-in engine acoustic profiles.
func Engines() []EngineSpec {
	out := make([]EngineSpec, len(catalog))
	copy(out, catalog)
	return out
}

// FindEngine looks up an engine architecture by slug ID.
func FindEngine(id string) (EngineSpec, bool) {
	for _, spec := range catalog {
		if spec.ID == id {
			return spec, true
		}
	}
	return EngineSpec{}, false
}

// PrimaryFiringHz computes the primary combustion pulse frequency in Hz at the
// supplied crankshaft speed (RPM).
func PrimaryFiringHz(spec EngineSpec, rpm float64) float64 {
	if rpm <= 0 || spec.CycleDeg <= 0 || spec.Cylinders <= 0 {
		return 0
	}
	pulsesPerRev := float64(spec.Cylinders) * (360.0 / spec.CycleDeg)
	return (rpm / 60.0) * pulsesPerRev
}

// HarmonicSpectrum returns key harmonic order frequencies (0.5x through 6x
// crankshaft speed) for acoustic analysis at the given RPM.
func HarmonicSpectrum(spec EngineSpec, rpm float64) []HarmonicPeak {
	if rpm <= 0 {
		return nil
	}
	orders := []float64{0.5, 1.0, 1.5, 2.0, 3.0, 4.0, 5.0, 6.0}
	crankHz := rpm / 60.0
	peaks := make([]HarmonicPeak, 0, len(orders))
	for _, order := range orders {
		peaks = append(peaks, HarmonicPeak{
			Order:     order,
			Frequency: math.Round(crankHz*order*100) / 100,
		})
	}
	return peaks
}

// WheelSpeedMph estimates vehicle speed in MPH for a 1-indexed gear (1..6) at
// the supplied RPM using the RevDyno reference drivetrain scaling constant.
func WheelSpeedMph(spec EngineSpec, gear int, rpm float64) float64 {
	if gear < 1 || gear > 6 || rpm <= 0 {
		return 0
	}
	totalRatio := spec.GearRatios[gear-1] * spec.FinalDrive
	if totalRatio <= 0 {
		return 0
	}
	mph := (rpm / (totalRatio * 840.0)) * 60.0
	return math.Round(mph*10) / 10
}
