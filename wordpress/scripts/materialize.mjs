// Vercel CLI 69 can leave a Go bootstrap outside its temporary upload tree.
import { readFileSync, writeFileSync, copyFileSync } from 'node:fs'
const dir = '.vercel/output/functions/api/index.func'
const path = dir + '/.vc-config.json'
const config = JSON.parse(readFileSync(path, 'utf8'))
if (config.filePathMap?.bootstrap) {
  copyFileSync(config.filePathMap.bootstrap, dir + '/bootstrap')
  delete config.filePathMap.bootstrap
  if (!Object.keys(config.filePathMap).length) delete config.filePathMap
  writeFileSync(path, JSON.stringify(config, null, 2))
}
