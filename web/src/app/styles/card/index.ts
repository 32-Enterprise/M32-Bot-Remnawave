// Вид «Карта» для реестра видов: главная, выбор тарифа и свои экраны вместо общих.
import './style.css'
import type { Screen } from '..'
import Buy from '../../Buy.svelte'
import Home from './Home.svelte'

const screen = (c: unknown) => c as Screen

export const CARD = {
  home: screen(Home),
  buy: screen(Buy),
}
