import styles from "./InputArea.module.css";
import ChatButtons from "./ChatButtons";
import { useState } from "react";

export default function InputArea({ currentUser, onSendMessage }) {
  const [inputValue, setInputValue] = useState("");

  const handleSend = () => {
    if (inputValue.trim()) {
      const message = {
        avatarSrc: currentUser.avatarSrc,
        messageContent: inputValue,
      };
      onSendMessage(message);
      setInputValue("");
    }
  };

  const handleKeyPress = (e) => {
    if (e.key == "Enter") {
      handleSend();
    }
  };

  return (
    <div className={styles.inputArea}>
      <input
        className={styles.inputForm}
        type="text"
        placeholder="Введите сообщение..."
        value={inputValue}
        onChange={(e) => setInputValue(e.target.value)}
        onKeyDown={handleKeyPress}
      />
      <ChatButtons onSend={handleSend} />
    </div>
  );
}
