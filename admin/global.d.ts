/// <reference types="vite/client" />

declare module 'virtual:local-icons' {
    import type { Component } from 'vue'

    export const localIcons: Record<string, Component>
    export const localIconNames: string[]
}
