import styles from "./ChatSideBar.module.css";

export default function AddButton({ onClick, imgSrc }) {
  return (
    <button className={styles.addTeamChatButton} onClick={onClick}>
      <img src={imgSrc}></img>
    </button>
  );
}
