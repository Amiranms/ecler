import React from 'react';
import Header from './components/Header';
import Hero from './components/Hero';
import MediaContainer from './components/MediaContainer';
import CTAButton from './components/CTAButton';
import './App.css';

function App() {
  return (
    <div className="App">
      <Header />
      <Hero />
      <MediaContainer />
      <CTAButton />
    </div>
  );
}

export default App;