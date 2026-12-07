import { mount } from 'svelte'
import '../lib/theme.css'
import App from './App.svelte'
import './tokens.css'
import './style.css'
import './controls.css'
import './blocks.css'
import './tables.css'
import './lists.css'
import './responsive.css'
import { startTheme } from './theme.svelte'

startTheme(window)
mount(App, { target: document.getElementById('root')! })
