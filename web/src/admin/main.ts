import { mount } from 'svelte'
import '../lib/theme.css'
import App from './App.svelte'
import './style.css'

mount(App, { target: document.getElementById('root')! })
