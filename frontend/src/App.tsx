import { MainLayout } from './components/Layout/MainLayout';
import { FeedbackProvider } from './components/ui/Feedback';
import './App.css';

function App() {
    return (
        <div id="App">
            <FeedbackProvider>
                <MainLayout />
            </FeedbackProvider>
        </div>
    );
}

export default App;
