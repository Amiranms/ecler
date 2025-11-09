import "./HeaderButton.css";

const defaultHeaderButtonClassName = "header-button";

const handleButtonClick = (buttonName) => {
  console.log(`${buttonName} clicked`);
};

export default function HeaderButton({ text }) {
  return (
    <button
      className={defaultHeaderButtonClassName}
      onClick={() => handleButtonClick(text)}
    >
      {text}
    </button>
  );
}
