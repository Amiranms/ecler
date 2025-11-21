import styles from "./InputArea.module.css";

export default function ModeButton({ children, imgSrc }) {
  return (
    <button className={styles.chatModeButton}>
      <img src={imgSrc} />
      {children}
    </button>
  );
}
