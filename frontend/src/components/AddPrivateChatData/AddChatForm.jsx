import styles from "./AddPrivateChatData.module.css";

const AddChatFormButtonText = "Create!";

export default function AddChatForm() {
  return (
    <div className={styles.inputFormContainer}>
      <input
        className={styles.inputForm}
        type="ChatName"
        name="ChatName"
        id="ChatName"
        required
        placeholder="New chat name"
      />
      <button className={styles.createChatButton}>
        {AddChatFormButtonText}
      </button>
    </div>
  );
}
