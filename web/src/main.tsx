import { render } from 'preact';
import './global.css';
import { App } from './components/App';

render(<App />, document.getElementById('app')!);
