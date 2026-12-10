import { readdirSync } from 'node:fs'
import { defineConfig, loadEnv, type Plugin } from 'vite'

const localIconsVirtualId = 'virtual:local-icons'
const resolvedLocalIconsId = `\0${localIconsVirtualId}`

export function createLocalIconsPlugin(iconsDir: string): Plugin {
    const readIconNames = () =>
        readdirSync(iconsDir)
            .filter((name) => name.endsWith('.svg'))
            .map((name) => name.slice(0, -4))
            .sort()

    const generate = () => {
        const names = readIconNames()
        const entries = names
            .map(
                (name) =>
                    `    ${JSON.stringify(`local-icon-${name}`)}: ` +
                    `defineAsyncComponent(() => import(${JSON.stringify(`~icons/local/${name}`)}))`
            )
            .join(',\n')

        return [
            `import { defineAsyncComponent } from 'vue'`,
            `export const localIcons = {`,
            entries,
            `}`,
            `export const localIconNames = ${JSON.stringify(names.map((name) => `local-icon-${name}`))}`,
            ``
        ].join('\n')
    }

    return {
        name: 'local-icons-auto',
        resolveId(id) {
            if (id === localIconsVirtualId) return resolvedLocalIconsId
        },
        load(id) {
            if (id === resolvedLocalIconsId) return generate()
        },
        configureServer(server) {
            const prefix = iconsDir.replace(/\\/g, '/') + '/'
            const invalidate = (file: string) => {
                if (!file.replace(/\\/g, '/').startsWith(prefix)) return
                const mod = server.moduleGraph.getModuleById(resolvedLocalIconsId)
                if (mod) server.moduleGraph.invalidateModule(mod)
                server.ws.send({ type: 'full-reload' })
            }

            server.watcher.add(iconsDir)
            server.watcher.on('add', invalidate)
            server.watcher.on('unlink', invalidate)
            server.watcher.on('change', invalidate)
        }
    }
}
