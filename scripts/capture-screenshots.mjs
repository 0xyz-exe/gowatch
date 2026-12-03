import { chromium } from '@playwright/test';
import fs from 'node:fs/promises';
const baseURL = process.env.GOWATCH_URL || 'http://127.0.0.1:8080';
await fs.mkdir('docs/screenshots', { recursive: true });
const browser = await chromium.launch({ headless: true, executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
for (const [name, viewport] of [['dashboard-dark',{width:1440,height:900}],['mobile-dashboard',{width:390,height:844}]]) {
  const page=await browser.newPage({viewport});
  await page.goto(baseURL,{waitUntil:'networkidle'});
  await page.screenshot({path:`docs/screenshots/${name}.png`,fullPage:true});
  await page.close();
}
await browser.close();
