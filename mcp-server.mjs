#!/usr/bin/env node
/**
 * Zero-dependency stdio MCP Server for automotive engine firing orders,
 * crankshaft harmonic frequencies, and 6-speed drivetrain ratios.
 * Companion project for RevDyno (https://carenginesimulator.com/).
 */
import readline from 'node:readline';
import { ENGINES, primaryFiringHz, wheelSpeedMph } from './cli.mjs';

const TOOLS = [
  {
    name: 'list_engine_architectures',
    description: 'List all 9 classic and exotic automotive engine architectures with firing orders, redline RPMs, peak outputs, and interactive browser audio links.',
    inputSchema: { type: 'object', properties: {} },
  },
  {
    name: 'calculate_engine_acoustics',
    description: 'Compute primary firing pulse frequency (Hz) and 6-speed wheel speed (MPH) for a given engine architecture and RPM.',
    inputSchema: {
      type: 'object',
      properties: {
        engineId: { type: 'string', description: 'Engine ID such as crossplane-v8, flatplane-v8, na-v10, na-v12, wankel-rotary, turbo-i4, flat6-boxer, diesel-i6, supercharged-v8' },
        rpm: { type: 'number', description: 'Crankshaft speed in RPM' },
        gear: { type: 'number', description: 'Gear number (1-6)' },
      },
      required: ['engineId', 'rpm'],
    },
  },
];

function send(msg) {
  process.stdout.write(`${JSON.stringify(msg)}\n`);
}

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
rl.on('line', (line) => {
  if (!line.trim()) return;
  let req;
  try {
    req = JSON.parse(line);
  } catch {
    return;
  }
  const { id, method, params } = req;
  if (method === 'initialize') {
    send({
      jsonrpc: '2.0',
      id,
      result: {
        protocolVersion: '2024-11-05',
        capabilities: { tools: {} },
        serverInfo: { name: 'engine-firing-order-acoustics', version: '0.1.0' },
      },
    });
  } else if (method === 'tools/list') {
    send({ jsonrpc: '2.0', id, result: { tools: TOOLS } });
  } else if (method === 'tools/call') {
    const name = params?.name;
    const args = params?.arguments ?? {};
    if (name === 'list_engine_architectures') {
      send({ jsonrpc: '2.0', id, result: { content: [{ type: 'text', text: JSON.stringify(ENGINES, null, 2) }] } });
    } else if (name === 'calculate_engine_acoustics') {
      const engine = ENGINES.find((e) => e.id === args.engineId);
      if (!engine) {
        send({ jsonrpc: '2.0', id, result: { isError: true, content: [{ type: 'text', text: `Unknown engineId: ${args.engineId}` }] } });
        return;
      }
      const rpm = Number(args.rpm) || engine.redlineRpm;
      const gear = Number(args.gear) || 1;
      const payload = {
        engine: engine.name,
        firingOrder: engine.firingOrder,
        rpm,
        primaryFiringHz: primaryFiringHz(engine, rpm),
        gear,
        wheelSpeedMph: wheelSpeedMph(engine, gear, rpm),
        demoUrl: engine.url,
      };
      send({ jsonrpc: '2.0', id, result: { content: [{ type: 'text', text: JSON.stringify(payload, null, 2) }] } });
    }
  }
});
