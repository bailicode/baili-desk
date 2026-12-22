/// <reference types="vite/client" />

declare module '*.vue' {
    import type {DefineComponent} from 'vue'
    const component: DefineComponent<{}, {}, any>
    export default component
}

declare module 'virtual:i18n/zh-CN' {
    const dict: Record<string, string>
    export default dict
}

declare module 'virtual:i18n/en' {
    const dict: Record<string, string>
    export default dict
}

declare module 'virtual:i18n/ja' {
    const dict: Record<string, string>
    export default dict
}
