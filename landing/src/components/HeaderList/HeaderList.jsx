import HeaderButton from "../HeaderButton/HeaderButton";

export default function HeaderList({ buttonNames }) {
  return (
    <ul>
      {buttonNames.map((b) => (
        <li>
          <HeaderButton text={b.text} />
        </li>
      ))}
    </ul>
  );
}
