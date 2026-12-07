import { mount } from 'svelte'
import '../lib/theme.css'
import App from './App.svelte'
import './style.css'
import './controls.css'
import './blocks.css'
import './tables.css'
import './responsive.css'

mount(App, { target: document.getElementById('root')! })
