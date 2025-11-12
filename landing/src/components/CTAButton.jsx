import React from "react";

const CTAButton = () => {
  const handleStartClick = () => {
    console.log("Start cooking clicked!");
  };

  return (
    <div>
      <button className="cta-button" onClick={handleStartClick}>
        start cook
      </button>
    </div>
  );
};

export default CTAButton;
