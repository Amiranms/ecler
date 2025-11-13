import "./HeaderButton.css";

const defaultHeaderButtonClassName = "header-button";

const handleButtonClick = (buttonName) => {
  console.log(`${buttonName} clicked`);
};

export default function HeaderButton({
  children,
  onClick = handleButtonClick,
  ...props
}) {
  return (
    <button
      className={defaultHeaderButtonClassName}
      onClick={() => onClick(children)}
      {...props}
    >
      {children}
    </button>
  );
}
