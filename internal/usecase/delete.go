package usecase

func (u *subscriptionUsecase) Delete(id int) error {
	u.logger.Info("Deleting subscription", "id", id)

	if err := u.repo.Delete(id); err != nil {
		u.logger.Error("Failed to delete subscription", "error", err)
		return err
	}

	return nil
}
