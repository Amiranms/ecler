import styles from "./InputArea.module.css";
import ChatButtons from "./ChatButtons";

export default function InputArea() {
  return (
    <div className={styles.inputArea}>
      <input
        className={styles.inputForm}
        type="text"
        placeholder="Введите сообщение..."
      />
      <ChatButtons />
    </div>
  );
}
