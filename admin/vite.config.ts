import { fileURLToPath, URL } from 'url'

import { defineConfig, loadEnv, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
// import vueJsx from '@vitejs/plugin-vue-jsx'
// import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import tailwindcss from '@tailwindcss/vite'
import Icons from 'unplugin-icons/vite'
import { FileSystemIconLoader } from 'unplugin-icons/loaders'

import { createLocalIconsPlugin } from './local-icons-auto.ts'

// import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

const videoJsElements = new Set(['video-player', 'video-skin'])

import viteCompression from 'vite-plugin-compression'
// import { visualizer } from 'rollup-plugin-visualizer'

// https://vitejs.dev/config/

export default defineConfig(({ mode }) => {
    const env = loadEnv(mode, process.cwd())
    const iconsDir = fileURLToPath(new URL('./src/assets/icons', import.meta.url))
    console.log(env)

    return {
        base: '/',
        build: {
            // sourcemap: false,
            // cssMinify: 'lightningcss',
            rolldownOptions: {
                // devtools: {}, // enable devtools mode
                external: ['XErr']
            }
        },

        server: {
            open: true,
            host: '0.0.0.0',
            port: 5180,
            proxy: {
                '/api/': {
                    target: env.VITE_APP_BASE_URL + '/',
                    changeOrigin: true,
                    ws: true
                }
            }
        },
        plugins: [
            tailwindcss({
                optimize: { minify: false }
            }),
            vue({
                template: {
                    compilerOptions: {
                        // 不要解析这些标签为 Vue 组件
                        isCustomElement: (tag: string) => videoJsElements.has(tag)
                    }
                }
            }),

            // vueJsx(),
            // AutoImport({
            //     imports: ['vue', 'vue-router'],
            //     // resolvers: [ElementPlusResolver()],
            //     eslintrc: {
            //         enabled: true
            //     }
            // }),
            Components({
                directoryAsNamespace: true,
                // 排除 video-player 目录下的文件
                globsExclude: ['**/video-player/**']
                // resolvers: [ElementPlusResolver()]
            }),
            // createStyleImportPlugin({
            //     resolves: [ElementPlusResolve()]
            // }),
            createLocalIconsPlugin(iconsDir),
            Icons({
                compiler: 'vue3',
                customCollections: {
                    local: FileSystemIconLoader(iconsDir, (svg) =>
                        svg
                            .replace(/<svg\b/, '<svg fill="currentColor"')
                            .replace(/\swidth="[^"]*"/, '')
                            .replace(/\sheight="[^"]*"/, '')
                    )
                },
                iconCustomizer(_collection, _icon, props) {
                    props.width = '1em'
                    props.height = '1em'
                    props.fill = 'currentColor'
                }
            })
            // viteCompression({
            //     algorithm: 'gzip'
            // })
            // viteCompression({
            //     algorithm: 'brotliCompress'
            // })

            // visualizer({
            //     gzipSize: false,
            //     brotliSize: false,
            //     emitFile: false,
            //     filename: 'test.html', //分析图生成的文件名
            //     open: true
            // })
        ],
        resolve: {
            alias: {
                '@': fileURLToPath(new URL('./src', import.meta.url))
            }
        }
    }
})
