// Вид «Свет»: главная и основа вида в основной сборке (главную рисует и макет вида в админке).
import './base.css'
import './kit.css'
import './boot.css'
import type { Component } from 'svelte'
import Home from './Home.svelte'

export { TABS } from './tabs'

/** Главная вида. */
export const HOME = Home as unknown as Component<{ params: Record<string, string> }>
