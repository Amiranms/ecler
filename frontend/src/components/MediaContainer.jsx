import React from 'react';

const MediaContainer = () => {
  return (
    <div className="media-container">
      <video className='typing-video' src="/typing-video.mov" autoPlay muted loop />
      <img className="main-img" src="/main-img.png" alt="Main content" />
    </div>
  );
};

export default MediaContainer;