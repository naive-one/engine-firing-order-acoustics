#!/usr/bin/env node
/**
 * Zero-dependency CLI for automotive engine firing-order & harmonic acoustics.
 * Companion tool for RevDyno (https://carenginesimulator.com/).
 */

export const ENGINES = [
  { id: 'crossplane-v8', name: '5.0L Cross-Plane V8', layout: '90-deg V8', cylinders: 8, cycleDeg: 720, firingOrder: '1-5-4-2-6-3-7-8', idleRpm: 720, redlineRpm: 7200, peakHp: 465, peakTorqueNm: 565, gearRatios: [3.24, 2.1, 1.42, 1.0, 0.81, 0.62], finalDrive: 3.73, url: 'https://carenginesimulator.com/v8-engine-simulator' },
  { id: 'flatplane-v8', name: '4.5L Flat-Plane V8', layout: '180-deg V8', cylinders: 8, cycleDeg: 720, firingOrder: '1-5-3-7-4-8-2-6', idleRpm: 950, redlineRpm: 9000, peakHp: 570, peakTorqueNm: 540, gearRatios: [3.08, 2.18, 1.63, 1.28, 1.03, 0.84], finalDrive: 4.1, url: 'https://carenginesimulator.com/v8-engine-simulator' },
  { id: 'na-v10', name: '5.2L Naturally Aspirated V10', layout: '90-deg V10', cylinders: 10, cycleDeg: 720, firingOrder: '1-6-5-10-2-7-3-8-4-9', idleRpm: 920, redlineRpm: 8700, peakHp: 610, peakTorqueNm: 560, gearRatios: [3.13, 2.05, 1.48, 1.16, 0.94, 0.78], finalDrive: 4.05, url: 'https://carenginesimulator.com/v10-engine-simulator' },
  { id: 'na-v12', name: '6.5L Naturally Aspirated V12', layout: '60-deg V12', cylinders: 12, cycleDeg: 720, firingOrder: '1-7-5-11-3-9-6-12-2-8-4-10', idleRpm: 900, redlineRpm: 9200, peakHp: 780, peakTorqueNm: 720, gearRatios: [3.15, 2.18, 1.62, 1.27, 1.02, 0.82], finalDrive: 3.91, url: 'https://carenginesimulator.com/v12-engine-simulator' },
  { id: 'wankel-rotary', name: '2.6L 4-Rotor Wankel', layout: '4-Rotor Wankel', cylinders: 4, cycleDeg: 360, firingOrder: '1-3-2-4 (90 deg)', idleRpm: 1450, redlineRpm: 10500, peakHp: 700, peakTorqueNm: 608, gearRatios: [3.21, 2.08, 1.45, 1.12, 0.9, 0.75], finalDrive: 4.3, url: 'https://carenginesimulator.com/rotary-engine-simulator' },
  { id: 'turbo-i4', name: '2.0L Turbo Inline-4', layout: 'Inline-4 Turbo', cylinders: 4, cycleDeg: 720, firingOrder: '1-3-4-2', idleRpm: 850, redlineRpm: 7500, peakHp: 380, peakTorqueNm: 480, gearRatios: [3.36, 2.09, 1.47, 1.1, 0.87, 0.71], finalDrive: 4.11, url: 'https://carenginesimulator.com/inline-4-engine-simulator' },
  { id: 'flat6-boxer', name: '4.0L Flat-6 Boxer', layout: '180-deg Boxer-6', cylinders: 6, cycleDeg: 720, firingOrder: '1-6-2-4-3-5', idleRpm: 920, redlineRpm: 9000, peakHp: 510, peakTorqueNm: 470, gearRatios: [3.12, 2.04, 1.48, 1.17, 0.96, 0.8], finalDrive: 4.0, url: 'https://carenginesimulator.com/boxer-engine-simulator' },
  { id: 'diesel-i6', name: '6.7L Turbo Diesel I6', layout: 'Inline-6 Diesel', cylinders: 6, cycleDeg: 720, firingOrder: '1-5-3-6-2-4', idleRpm: 650, redlineRpm: 3400, peakHp: 420, peakTorqueNm: 1356, gearRatios: [3.75, 2.15, 1.42, 1.0, 0.78, 0.63], finalDrive: 3.42, url: 'https://carenginesimulator.com/diesel-engine-simulator' },
  { id: 'supercharged-v8', name: '6.2L Supercharged V8', layout: '90-deg V8 Blower', cylinders: 8, cycleDeg: 720, firingOrder: '1-8-4-3-6-5-7-2', idleRpm: 750, redlineRpm: 6500, peakHp: 797, peakTorqueNm: 959, gearRatios: [2.97, 2.07, 1.43, 1.0, 0.8, 0.63], finalDrive: 3.7, url: 'https://carenginesimulator.com/v8-engine-simulator' },
];

export function primaryFiringHz(engine, rpm) {
  const pulsesPerRev = engine.cylinders * (360 / engine.cycleDeg);
  return Math.round((rpm / 60) * pulsesPerRev * 100) / 100;
}

export function wheelSpeedMph(engine, gear, rpm) {
  if (gear < 1 || gear > 6 || rpm <= 0) return 0;
  const totalRatio = engine.gearRatios[gear - 1] * engine.finalDrive;
  return Math.round(((rpm / (totalRatio * 840)) * 60) * 10) / 10;
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const [cmd = 'list', engineId = 'crossplane-v8', rpmArg = '6000', gearArg = '1'] = process.argv.slice(2);
  if (cmd === 'list') {
    for (const e of ENGINES) {
      console.log(`${e.id.padEnd(16)} | ${e.firingOrder.padEnd(28)} | ${e.redlineRpm} RPM | ${e.url}`);
    }
  } else if (cmd === 'calc') {
    const engine = ENGINES.find((e) => e.id === engineId);
    if (!engine) {
      console.error(`Unknown engine id: ${engineId}`);
      process.exit(1);
    }
    const rpm = Number(rpmArg) || engine.redlineRpm;
    const gear = Number(gearArg) || 1;
    console.log(JSON.stringify({
      engine: engine.name,
      firingOrder: engine.firingOrder,
      rpm,
      primaryFiringHz: primaryFiringHz(engine, rpm),
      gear,
      wheelSpeedMph: wheelSpeedMph(engine, gear, rpm),
      interactiveDemo: engine.url,
    }, null, 2));
  }
}
